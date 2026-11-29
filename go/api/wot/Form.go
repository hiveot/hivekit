// Package td with API interface definitions for forms
package wot

import (
	"fmt"
	"log/slog"
	"net/url"

	"github.com/hiveot/hivekit/go/utils"
)

// Form can be viewed as a statement of "To perform an operation type operation on form context, make a
// request method request to submission target" where the optional form fields may further describe the required
// request. In Thing Descriptions, the form context is the surrounding Object, such as Properties, Actions, and
// Events or the Thing itself for meta-interactions.
type Form map[string]any

// GetHRef returns the form's href field
// Since hrefs are mandatory, this returns an empty string if not present
// // WARNING: a form href can be relative. Always check and include TD Base if this is the case.
// func (f Form) GetHRef() (href string) {
// 	val, found := f["href"]
// 	if found && val != nil {
// 		return val.(string)
// 	}
// 	return ""
// }

// GetHRef returns the form's href field.
// This returns an empty string if not found.
// See also ResolveHRef
func (f Form) GetHRef() (href string, found bool) {

	value, found := f["href"]
	if found {
		href, _ = value.(string)
	}
	return href, found
}

// GetOperation returns the first of a form's operation
func (f Form) GetOperation() string {
	ops := f.GetOperations()
	if len(ops) > 0 {
		return ops[0]
	}
	return ""
}

// GetOperations returns the list of form's operations or nil if the form has no operations
// The form operation can be stored as a single string, or an array of strings
func (f Form) GetOperations() []string {
	val := f["op"]
	if val == nil {
		err := fmt.Errorf("Form has no operation. ")
		slog.Warn(err.Error())
		return nil
	}
	if valStr, ok := val.(string); ok {
		return []string{valStr}
	}
	if valList, ok := val.([]string); ok {
		if len(valList) == 0 {
			return nil
		}
		return valList
	}
	// unmarshalling a TD can translate as array of interface{}
	if ifList, ok := val.([]interface{}); ok {
		strList := make([]string, len(ifList)) //
		for i, v := range ifList {
			strList[i], _ = v.(string)
		}
		return strList
	}
	// not sure what this is, return it to allow for debugging
	return []string{fmt.Sprintf("%v", val)}
}

// GetMethodName returns the form's HTTP "htv:methodName" field
func (f Form) GetMethodName() (method string, found bool) {
	val, found := f["htv:methodName"]
	if val != nil {
		return val.(string), found
	}
	return "", found
}

// GetSubprotocol returns the form's subprotoco field
func (f Form) GetSubprotocol() (subp string, found bool) {
	val, found := f["subprotocol"]
	if val != nil {
		return val.(string), found
	}
	return "", found
}

// ResolveHRef resolves the form's URL merging it with the provided base according
// to RFC3986 and optionally merged with URI variables and query parameters.
// This returns an error if the url cannot be parsed
func (f Form) ResolveHRef(base string, uriVars map[string]string) (
	hrefURL *url.URL, err error) {

	hrefURL, err = url.Parse(base)

	val, found := f["href"]
	if found && val != nil {
		formURL, err := url.Parse(val.(string))
		if err == nil {
			hrefURL = hrefURL.ResolveReference(formURL)
		}
	}
	if uriVars != nil {
		// handle path variables
		hrefURL.Path = utils.Substitute(hrefURL.Path, uriVars)
		// handle query parameters
		qp := hrefURL.Query()
		for k, v := range uriVars {
			if qp.Has(k) {
				qp.Set(k, v)
			}
		}
		if len(qp) > 0 {
			hrefURL.RawQuery = qp.Encode()
		}
	}
	return hrefURL, err
}

// SetMethodName sets the form's HTTP "htv:methodName" field
func (f Form) SetMethodName(method string) Form {
	f["htv:methodName"] = method
	return f
}

// SetSubprotocol sets the form's subprotocol field
func (f Form) SetSubprotocol(subp string) Form {
	f["subprotocol"] = subp
	return f
}

// NewForm creates a new form instance
//
//	operation is required
//	href can be a relative path is base is set.
func NewForm(operation string, href string) Form {
	f := Form{
		"op":   operation,
		"href": href,
	}
	return f
}
