package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	daptinClient "github.com/daptin/daptin-go-client"
)

// RelationTargetType derives the related entity type from a Daptin relation column.
func RelationTargetType(relationColumn string) string {
	return strings.TrimSuffix(relationColumn, "_id")
}

// RelationshipJoinTableName returns the generated Daptin join table for a relation.
// Deprecated: Generated join tables are internal. Use the relationship endpoint for writes.
func RelationshipJoinTableName(entityName, relationColumn string) string {
	targetType := RelationTargetType(relationColumn)
	sourceColumn := entityName + "_id"
	targetColumn := targetType + "_id"
	return entityName + "_" + sourceColumn + "_has_" + targetType + "_" + targetColumn
}

// FindRelated fetches related rows via a relationship column.
// GET /api/{entity}/{referenceId}/{relationColumn}
func (e *ExtendedClient) FindRelated(entityName, referenceId, relationColumn string, parameters daptinClient.DaptinQueryParameters) ([]daptinClient.JsonApiObject, error) {
	page, err := e.FindRelatedPage(entityName, referenceId, relationColumn, parameters)
	if err != nil {
		return nil, err
	}
	return page.Rows, nil
}

type RelatedPage struct {
	Rows  []daptinClient.JsonApiObject
	Meta  map[string]interface{}
	ToOne bool // An object or null is complete even when page size is one.
}

func (e *ExtendedClient) FindRelatedPage(entityName, referenceId, relationColumn string, parameters daptinClient.DaptinQueryParameters) (RelatedPage, error) {
	req := e.nextRequest()

	u := buildRelatedURL(e.Endpoint, entityName, referenceId, relationColumn, parameters)
	slog.Debug("FindRelated", "url", u)

	resp, err := req.Get(u)
	if err := e.checkResponse(resp, err); err != nil {
		return RelatedPage{}, err
	}

	var responseObject map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &responseObject); err != nil {
		return RelatedPage{}, fmt.Errorf("parse related response: %w", err)
	}

	data, ok := responseObject["data"]
	if !ok {
		return RelatedPage{}, fmt.Errorf("malformed related response: missing JSON:API data")
	}

	meta, _ := responseObject["meta"].(map[string]interface{})
	switch value := data.(type) {
	case nil:
		return RelatedPage{Rows: []daptinClient.JsonApiObject{}, Meta: meta, ToOne: true}, nil
	case map[string]interface{}:
		return RelatedPage{Rows: []daptinClient.JsonApiObject{value}, Meta: meta, ToOne: true}, nil
	case []interface{}:
		rows := make([]daptinClient.JsonApiObject, 0, len(value))
		for _, item := range value {
			if m, ok := item.(map[string]interface{}); ok {
				rows = append(rows, m)
			}
		}
		return RelatedPage{Rows: rows, Meta: meta}, nil
	default:
		return RelatedPage{}, fmt.Errorf("malformed related response: expected JSON:API data array, object or null")
	}
}

func buildRelatedURL(endpoint, entityName, referenceId, relationColumn string, parameters daptinClient.DaptinQueryParameters) string {
	u := endpoint + "/api/" + entityName + "/" + referenceId + "/" + relationColumn
	if len(parameters) == 0 {
		return u
	}
	query := url.Values{}
	for key, value := range parameters {
		query.Set(key, fmt.Sprintf("%v", value))
	}
	return u + "?" + query.Encode()
}

// AddRelation associates a target entity with a source via JSON:API relationships endpoint.
// PATCH /api/{entity}/{referenceId}/relationships/{relationColumn}
func (e *ExtendedClient) AddRelation(entityName, referenceId, relationColumn, targetType, targetRefId string) error {
	slog.Debug("AddRelation", "entity", entityName, "ref", referenceId, "relation", relationColumn, "target_type", targetType, "target_ref", targetRefId)
	body := map[string]interface{}{
		"data": []map[string]interface{}{
			{"type": targetType, "id": targetRefId},
		},
	}

	resp, err := e.nextRequest().SetBody(body).Patch(
		e.Endpoint + "/api/" + entityName + "/" + referenceId + "/relationships/" + relationColumn,
	)
	return e.checkResponse(resp, err)
}

var ErrScopedRelationshipsUnsupported = errors.New("relationship attribute writes require --scoped-relationships and Daptin v0.13.79 or a compatible server")

// AddRelationWithAttributes creates or updates one link with its attributes in a single request.
func (e *ExtendedClient) AddRelationWithAttributes(entityName, referenceId, relationColumn, targetRefId string, attributes map[string]interface{}) error {
	return e.writeRelationAttributes(http.MethodPost, entityName, referenceId, relationColumn, targetRefId, attributes)
}

// UpdateRelationAttributes updates one existing link through its public relationship endpoint.
// The endpoint returns no resource body on success.
func (e *ExtendedClient) UpdateRelationAttributes(entityName, referenceId, relationColumn, targetRefId string, attributes map[string]interface{}) (daptinClient.JsonApiObject, error) {
	if len(attributes) == 0 {
		return nil, nil
	}
	return nil, e.writeRelationAttributes(http.MethodPatch, entityName, referenceId, relationColumn, targetRefId, attributes)
}

func (e *ExtendedClient) writeRelationAttributes(method, entityName, referenceId, relationColumn, targetRefId string, attributes map[string]interface{}) error {
	if !e.ScopedRelationships {
		return ErrScopedRelationshipsUnsupported
	}
	if len(attributes) == 0 {
		return fmt.Errorf("relationship attributes are required")
	}

	body := map[string]interface{}{
		"data": []map[string]interface{}{{
			"type":       RelationTargetType(relationColumn),
			"id":         targetRefId,
			"attributes": attributes,
		}},
	}
	u := e.Endpoint + "/api/" + url.PathEscape(entityName) + "/" + url.PathEscape(referenceId) + "/relationships/" + url.PathEscape(relationColumn)
	resp, err := e.nextRequest().SetHeader("Content-Type", "application/vnd.api+json").SetBody(body).Execute(method, u)
	return e.checkResponse(resp, err)
}

// RemoveRelation removes a relationship association via JSON:API relationships endpoint.
// DELETE /api/{entity}/{referenceId}/relationships/{relationColumn}
func (e *ExtendedClient) RemoveRelation(entityName, referenceId, relationColumn, targetType, targetRefId string) error {
	slog.Debug("RemoveRelation", "entity", entityName, "ref", referenceId, "relation", relationColumn, "target_type", targetType, "target_ref", targetRefId)
	body := map[string]interface{}{
		"data": []map[string]interface{}{
			{"type": targetType, "id": targetRefId},
		},
	}

	resp, err := e.nextRequest().SetBody(body).Delete(
		e.Endpoint + "/api/" + entityName + "/" + referenceId + "/relationships/" + relationColumn,
	)
	return e.checkResponse(resp, err)
}
