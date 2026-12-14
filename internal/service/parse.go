package service

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/aliyun/alibabacloud-kms-agent/internal/model"
)

func getSecretParams(r *http.Request, pathPrefix string) (*model.GetSecretParams, error) {
	var params *model.GetSecretParams
	var err error

	if r.URL.Path == QueryStylePath {
		params, err = getParamsFromQuery(r)
	}

	if strings.HasPrefix(r.URL.Path, pathPrefix) {
		params, err = getParamsFromPath(r, pathPrefix)
	}

	return params, err
}

func getParamsFromQuery(r *http.Request) (*model.GetSecretParams, error) {
	params := &model.GetSecretParams{}
	query, err := parseRawQuery(r)
	if err != nil {
		return nil, err
	}

	if val, exists := query[QueryParamsSecretId]; exists {
		params.SecretID = val[0]
	} else {
		return nil, errors.New("missing parameter secretId")
	}

	if val, exists := query[QueryParamsVersionId]; exists {
		params.VersionID = val[0]
	}
	// Compatible with vault format
	if val, exists := query[QueryParamsVersion]; exists {
		params.VersionID = val[0]
	}
	if val, exists := query[QueryParamsVersionStage]; exists {
		params.VersionStage = val[0]
	}
	if err := parseForceRefresh(query, params); err != nil {
		return nil, err
	}
	for param := range query {
		if param != QueryParamsSecretId && param != QueryParamsVersionId && param != QueryParamsVersion && param != QueryParamsVersionStage && param != QueryParamsForceRefresh {
			return nil, fmt.Errorf("unknown parameter: %s", param)
		}
	}
	return params, nil
}

func getParamsFromPath(r *http.Request, pathPrefix string) (*model.GetSecretParams, error) {
	params := &model.GetSecretParams{}
	secretPath := r.URL.Path
	if !strings.HasPrefix(secretPath, pathPrefix) || len(secretPath) <= len(pathPrefix) {
		return nil, errors.New("missing secret ID")
	}
	params.SecretID = secretPath[len(pathPrefix):]

	query, err := parseRawQuery(r)
	if err != nil {
		return nil, err
	}
	if val, exists := query[QueryParamsVersionId]; exists {
		params.VersionID = val[0]
	}
	// Compatible with vault format
	if val, exists := query[QueryParamsVersion]; exists {
		params.VersionID = val[0]
	}
	if val, exists := query[QueryParamsVersionStage]; exists {
		params.VersionStage = val[0]
	}
	if err := parseForceRefresh(query, params); err != nil {
		return nil, err
	}
	for param := range query {
		if param != QueryParamsVersionId && param != QueryParamsVersion && param != QueryParamsVersionStage && param != QueryParamsForceRefresh {
			return nil, fmt.Errorf("unknown parameter: %s", param)
		}
	}
	return params, nil
}

func parseRawQuery(r *http.Request) (url.Values, error) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return nil, errors.New("invalid query string")
	}
	return query, nil
}

func parseForceRefresh(query url.Values, params *model.GetSecretParams) error {
	val, exists := query[QueryParamsForceRefresh]
	if !exists {
		return nil
	}
	// A repeated forceRefresh is ambiguous: honoring only the first value could
	// silently downgrade an intended forced read to a cached one.
	if len(val) != 1 {
		return errors.New("invalid parameter forceRefresh: repeated parameter")
	}
	forceRefresh, err := strconv.ParseBool(val[0])
	if err != nil {
		return fmt.Errorf("invalid parameter forceRefresh: %s", val[0])
	}
	params.ForceRefresh = forceRefresh
	return nil
}
