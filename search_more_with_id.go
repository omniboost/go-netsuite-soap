package netsuite

import (
	"encoding/xml"
	"net/http"
	"net/url"

	"github.com/omniboost/go-netsuite-soap/utils"
	"github.com/pkg/errors"
)

// NewSearchMoreWithIdRequest fetches page pageIndex (1-based) of an earlier
// search, identified by the searchId of that search's result. T is the record
// type of the original search (e.g. Classification), so the records decode the
// same way as in the search's own response.
//
// The page size is the one of the original search: keep the client's
// SearchPreferences unchanged between the search and its searchMoreWithId
// requests.
func NewSearchMoreWithIdRequest[T any](c *Client, searchID string, pageIndex int) SearchMoreWithIdRequest[T] {
	r := SearchMoreWithIdRequest[T]{
		client:  c,
		method:  http.MethodPost,
		headers: http.Header{},
	}

	r.queryParams = &SearchMoreWithIdRequestQueryParams{}
	r.pathParams = &SearchMoreWithIdRequestPathParams{}
	r.requestBody = SearchMoreWithIdRequestBody{
		SearchID:  searchID,
		PageIndex: pageIndex,
	}
	return r
}

type SearchMoreWithIdRequest[T any] struct {
	client      *Client
	queryParams *SearchMoreWithIdRequestQueryParams
	pathParams  *SearchMoreWithIdRequestPathParams
	method      string
	headers     http.Header
	requestBody SearchMoreWithIdRequestBody
}

func (r SearchMoreWithIdRequest[T]) SOAPAction() string {
	return "searchMoreWithId"
}

type SearchMoreWithIdRequestQueryParams struct {
}

func (p SearchMoreWithIdRequestQueryParams) ToURLValues() (url.Values, error) {
	encoder := utils.NewSchemaEncoder()
	params := url.Values{}

	err := encoder.Encode(p, params)
	if err != nil {
		return params, err
	}

	return params, nil
}

func (r *SearchMoreWithIdRequest[T]) QueryParams() QueryParams {
	return r.queryParams
}

type SearchMoreWithIdRequestPathParams struct {
}

func (p *SearchMoreWithIdRequestPathParams) Params() map[string]string {
	return map[string]string{}
}

func (r *SearchMoreWithIdRequest[T]) PathParams() PathParams {
	return r.pathParams
}

func (r *SearchMoreWithIdRequest[T]) SetMethod(method string) {
	r.method = method
}

func (r *SearchMoreWithIdRequest[T]) Method() string {
	return r.method
}

type SearchMoreWithIdRequestBody struct {
	XMLName xml.Name `xml:"platformMsgs:searchMoreWithId"`

	SearchID  string `xml:"platformMsgs:searchId"`
	PageIndex int    `xml:"platformMsgs:pageIndex"`
}

func (r *SearchMoreWithIdRequest[T]) RequestBody() *SearchMoreWithIdRequestBody {
	return &r.requestBody
}

func (r *SearchMoreWithIdRequest[T]) RequestBodyInterface() interface{} {
	return &r.requestBody
}

func (r *SearchMoreWithIdRequest[T]) SetRequestBody(body SearchMoreWithIdRequestBody) {
	r.requestBody = body
}

func (r *SearchMoreWithIdRequest[T]) NewResponseBody() *SearchMoreWithIdRequestResponseBody[T] {
	return &SearchMoreWithIdRequestResponseBody[T]{}
}

type SearchMoreWithIdRequestResponseBody[T any] struct {
	XMLName xml.Name `xml:"searchMoreWithIdResponse"`

	SearchResult struct {
		PlatformCore string `xml:"platformCore,attr"`
		Status       struct {
			IsSuccess string `xml:"isSuccess,attr"`
		} `xml:"status"`
		TotalRecords string `xml:"totalRecords"`
		PageSize     string `xml:"pageSize"`
		TotalPages   string `xml:"totalPages"`
		PageIndex    string `xml:"pageIndex"`
		SearchId     string `xml:"searchId"`
		RecordList   struct {
			Record []T `xml:"record"`
		} `xml:"recordList"`
	} `xml:"searchResult"`
}

func (r *SearchMoreWithIdRequest[T]) URL() (*url.URL, error) {
	u, err := r.client.GetEndpointURL("", r.PathParams())
	return &u, err
}

func (r *SearchMoreWithIdRequest[T]) Do() (SearchMoreWithIdRequestResponseBody[T], error) {
	var err error

	// Create http request
	req, err := r.client.NewRequest(nil, r)
	if err != nil {
		return *r.NewResponseBody(), err
	}

	// Process query parameters
	err = utils.AddQueryParamsToRequest(r.QueryParams(), req, false)
	if err != nil {
		return *r.NewResponseBody(), err
	}

	responseBody := r.NewResponseBody()
	_, err = r.client.Do(req, responseBody)
	if err != nil {
		return *responseBody, errors.WithStack(err)
	}

	return *responseBody, nil
}
