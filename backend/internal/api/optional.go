package api

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

// Optional is a request field that can be told apart in three states, which a
// plain *T cannot do (it reads both a missing field and null as nil):
//
//	{}                     Set == false               leave it unchanged
//	{"field": null}        Set == true, Value == nil  clear it
//	{"field": "x"}         Set == true, Value != nil  set it
//
// Use it for nullable fields in PATCH requests. For fields that can't be null,
// a plain *T is enough: nil already means "not sent".
type Optional[T any] struct {
	Set   bool
	Value *T
}

// UnmarshalJSONFrom runs only when the key is present in the body, so reaching
// it at all is what marks the field as Set. It takes the decoder rather than
// the raw bytes (UnmarshalJSON) because the decoder knows the field's path, so
// a wrong type is reported with the field name. A null leaves Value nil.
func (o *Optional[T]) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	o.Set = true
	return json.UnmarshalDecode(dec, &o.Value)
}
