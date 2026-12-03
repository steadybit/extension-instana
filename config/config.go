// Copyright 2025 steadybit GmbH. All rights reserved.

package config

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/kelseyhightower/envconfig"
	"github.com/rs/zerolog/log"
	"github.com/steadybit/extension-instana/types"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Specification is the configuration specification for the extension. Configuration values can be applied
// through environment variables. Learn more through the documentation of the envconfig package.
// https://github.com/kelseyhightower/envconfig
type Specification struct {
	// The Instana Base Url, like 'https://unit-example.instana.io'
	BaseUrl string `json:"baseUrl" split_words:"true" required:"true"`
	// The Instana API Token
	ApiToken           string `json:"apiToken" split_words:"true" required:"true"`
	InsecureSkipVerify bool   `json:"insecureSkipVerify" split_words:"true" default:"false"`
}

var (
	Config Specification
)

func ParseConfiguration() {
	err := envconfig.Process("steadybit_extension", &Config)
	if err != nil {
		log.Fatal().Err(err).Msgf("Failed to parse configuration from environment.")
	}
	Config.BaseUrl = strings.TrimSuffix(Config.BaseUrl, "/")
}

func ValidateConfiguration() {
	// envconfig's `required:"true"` only checks that the variable is *set*: an empty
	// value satisfies it, so the extension would start with a blank configuration and
	// fail much later against the target system. Reject blank values here instead.
	if strings.TrimSpace(Config.BaseUrl) == "" {
		log.Fatal().Msg("STEADYBIT_EXTENSION_BASE_URL must not be empty.")
	}
	if strings.TrimSpace(Config.ApiToken) == "" {
		log.Fatal().Msg("STEADYBIT_EXTENSION_API_TOKEN must not be empty.")
	}
}
func (s *Specification) GetSnapshotIds(_ context.Context, applicationPerspectiveId string) ([]string, error) {
	requestUrl := fmt.Sprintf("%s/api/infrastructure-monitoring/snapshots?query=entity.application.id:%s&size=20000", s.BaseUrl, url.QueryEscape(applicationPerspectiveId))

	responseBody, response, err := s.do(requestUrl, "GET", nil)
	if err != nil {
		log.Error().Err(err).Msgf("Failed to get snapshot-ids from Instana. Full response %+v", string(responseBody))
		return nil, err
	}

	if response.StatusCode != 200 {
		log.Error().Int("code", response.StatusCode).Err(err).Msgf("Unexpected response %+v", string(responseBody))
		return nil, errors.New("unexpected response code")
	}

	var result types.SnapshotSearchResponse
	if responseBody != nil {
		err = json.Unmarshal(responseBody, &result)
		if err != nil {
			log.Error().Err(err).Str("body", string(responseBody)).Msgf("Failed to parse body")
			return nil, err
		} else {
			if len(result.Items) == 20000 {
				log.Warn().Msgf("There are more than 20000 snapshots for application perspective %s. Only the first 20000 will be considered. You might miss events.", applicationPerspectiveId)
			}
			snapshotIds := make([]string, 0, len(result.Items))
			for _, snapshot := range result.Items {
				snapshotIds = append(snapshotIds, snapshot.SnapshotId)
			}
			return snapshotIds, nil
		}
	} else {
		log.Error().Err(err).Msgf("Empty response body")
		return nil, errors.New("empty response body")
	}
}

func (s *Specification) GetEvents(_ context.Context, from time.Time, to time.Time, eventTypeFilters []string) ([]types.Event, error) {
	requestUrl := fmt.Sprintf("%s/api/events?from=%d&to=%d", s.BaseUrl, from.UnixMilli(), to.UnixMilli())
	for _, eventTypeFilter := range eventTypeFilters {
		requestUrl = fmt.Sprintf("%s&eventTypeFilters=%s", requestUrl, url.QueryEscape(eventTypeFilter))
	}

	responseBody, response, err := s.do(requestUrl, "GET", nil)
	if err != nil {
		log.Error().Err(err).Msgf("Failed to get events from Instana. Full response %+v", string(responseBody))
		return nil, err
	}

	if response.StatusCode != 200 {
		log.Error().Int("code", response.StatusCode).Err(err).Msgf("Unexpected response %+v", string(responseBody))
		return nil, errors.New("unexpected response code")
	}

	var result []types.Event
	if responseBody != nil {
		err = json.Unmarshal(responseBody, &result)
		if err != nil {
			log.Error().Err(err).Str("body", string(responseBody)).Msgf("Failed to parse body")
			return nil, err
		}
	}

	return result, err
}

func (s *Specification) GetApplicationPerspectives(_ context.Context, page int, pageSize int) (*types.ApplicationPerspectiveResponse, error) {
	url := fmt.Sprintf("%s/api/application-monitoring/applications?page=%d&pageSize=%d", s.BaseUrl, page, pageSize)

	responseBody, response, err := s.do(url, "GET", nil)
	if err != nil {
		log.Error().Int("page", page).Int("pageSize", pageSize).Err(err).Msgf("Failed to get application perspectives from Instana. Full response %+v", string(responseBody))
		return nil, err
	}

	if response.StatusCode != 200 {
		log.Error().Int("code", response.StatusCode).Int("page", page).Int("pageSize", pageSize).Err(err).Msgf("Unexpected response %+v", string(responseBody))
		return nil, errors.New("unexpected response code")
	}

	var result types.ApplicationPerspectiveResponse
	if responseBody != nil {
		err = json.Unmarshal(responseBody, &result)
		if err != nil {
			log.Error().Int("page", page).Int("pageSize", pageSize).Err(err).Str("body", string(responseBody)).Msgf("Failed to parse body")
			return nil, err
		}
		return &result, err
	} else {
		log.Error().Int("page", page).Int("pageSize", pageSize).Err(err).Msgf("Empty response body")
		return nil, errors.New("empty response body")
	}
}

func (s *Specification) CreateMaintenanceWindow(_ context.Context, maintenanceWindow types.CreateMaintenanceWindowRequest) (*string, *http.Response, error) {
	b, err := json.Marshal(maintenanceWindow)
	if err != nil {
		log.Error().Err(err).Msgf("Failed to marshal request")
		return nil, nil, err
	}

	responseBody, response, err := s.do(fmt.Sprintf("%s/api/settings/v2/maintenance/%s", s.BaseUrl, url.PathEscape(maintenanceWindow.Id)), "PUT", b)
	if err != nil {
		return nil, response, err
	}

	if response.StatusCode != 200 {
		log.Error().Int("code", response.StatusCode).Err(err).Msgf("Unexpected response %+v", string(responseBody))
		return nil, response, errors.New("unexpected response code")
	}

	var result types.CreateMaintenanceWindowRequest
	if responseBody != nil {
		err = json.Unmarshal(responseBody, &result)
		if err != nil {
			log.Error().Err(err).Str("body", string(responseBody)).Msgf("Failed to parse response body")
			return nil, response, err
		}
	}

	return &result.Id, response, err
}

func (s *Specification) DeleteMaintenanceWindow(_ context.Context, maintenanceWindowId string) (*http.Response, error) {
	responseBody, response, err := s.do(fmt.Sprintf("%s/api/settings/v2/maintenance/%s", s.BaseUrl, url.PathEscape(maintenanceWindowId)), "DELETE", nil)
	if err != nil {
		return response, err
	}
	// A 404 means the maintenance window is already gone; the caller reports it as such.
	if response.StatusCode != http.StatusNotFound && (response.StatusCode < 200 || response.StatusCode > 299) {
		return response, fmt.Errorf("unexpected response code %d: %s", response.StatusCode, strings.TrimSpace(string(responseBody)))
	}
	return response, nil
}

func (s *Specification) do(url string, method string, body []byte) ([]byte, *http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}
	request, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		log.Error().Err(err).Msgf("Failed to create request")
		return nil, nil, err
	}
	request.Header.Set("Content-Type", "application/json; charset=UTF-8")
	request.Header.Set("Authorization", fmt.Sprintf("apiToken %s", s.ApiToken))

	client := &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: s.InsecureSkipVerify},
	}}
	response, err := client.Do(request)
	if err != nil {
		log.Error().Err(err).Msgf("Failed to execute request")
		return nil, response, err
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			log.Error().Err(err).Msgf("Failed to close response body")
		}
	}(response.Body)

	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		log.Error().Err(err).Msgf("Failed to read body")
		return nil, response, err
	}

	return responseBody, response, err
}
