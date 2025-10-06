package logger

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"reflect"
)

type Encoding int

const (
	EncodingJSON Encoding = iota
	EncodingXML
	EncodingForm
	EncodingText
)

// FormatRequest converts an HTTP request into flattened key-value pairs
func FormatRequest(req *http.Request, e Encoding) (map[string]any, error) {
	result := make(map[string]any)

	result["http.method"] = req.Method
	result["http.url"] = req.URL.String()

	for k, v := range req.Header {
		result[fmt.Sprintf("http.header.%s", k)] = fmt.Sprintf("%v", v)
	}

	if req.Body != nil {
		bodyBytes, _ := io.ReadAll(req.Body)
		req.Body = io.NopCloser(bytes.NewBuffer(bodyBytes)) // restore body

		switch e {
		case EncodingJSON:
			//Todo duplicated code
			if flat, err := FlattenJSON(bodyBytes); err == nil {
				for k, v := range flat {
					result["http.body."+k] = v
				}
			} else {
				result["http.body.raw"] = string(bodyBytes)
			}
		case EncodingXML:
			if flat, err := FlattenXml(bodyBytes); err == nil {
				for k, v := range flat {
					result["http.body."+k] = v
				}
			} else {
				result["http.body.raw"] = string(bodyBytes)
			}
		default:
			result["http.body.raw"] = string(bodyBytes)
		}

	}

	return result, nil
}

func FormatResponse(res *http.Response, e Encoding) (map[string]string, error) {
	// Todo update to any
	result := make(map[string]string)

	// Todo, read content type header
	result["http.status_code"] = fmt.Sprintf("%d", res.StatusCode)

	// Headers
	for k, v := range res.Header {
		result[fmt.Sprintf("http.header.%s", k)] = fmt.Sprintf("%v", v)
	}

	// Body
	if res.Body != nil {
		bodyBytes, _ := io.ReadAll(res.Body)
		res.Body = io.NopCloser(bytes.NewBuffer(bodyBytes)) // restore

		if flat, err := FlattenJSON(bodyBytes); err == nil {
			for k, v := range flat {
				result["http.body."+k] = v
			}
		} else {
			result["http.body.raw"] = string(bodyBytes)
		}
	}

	return result, nil
}

// Flatten takes any nested structure and returns flat key-value pairs
func Flatten(prefix string, v interface{}, out map[string]any) {
	val := reflect.ValueOf(v)

	switch val.Kind() {
	case reflect.Map:
		for _, key := range val.MapKeys() {
			Flatten(fmt.Sprintf("%s.%v", prefix, key), val.MapIndex(key).Interface(), out)
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < val.Len(); i++ {
			Flatten(fmt.Sprintf("%s[%d]", prefix, i), val.Index(i).Interface(), out)
		}
	default:
		out[prefix] = fmt.Sprintf("%v", v)
	}
}

// FlattenJSON is a helper that works directly on JSON bytes
func FlattenJSON(data []byte) (map[string]any, error) {
	var raw interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	out := make(map[string]any)
	Flatten("root", raw, out)
	return out, nil
}

func FlattenXml(data []byte) (map[string]any, error) {
	var raw interface{}
	if err := xml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	out := make(map[string]any)
	Flatten("root", raw, out)
	return out, nil
}
