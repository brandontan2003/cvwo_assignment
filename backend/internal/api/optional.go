package api

import "encoding/json"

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

// UnmarshalJSON runs only when the key is present in the body, so reaching it
// at all is what marks the field as Set.
func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	o.Set = true
	if string(data) == "null" {
		o.Value = nil
		return nil
	}
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return err // encoding/json adds the field name, so DecodeJSON's message still names it
	}
	o.Value = &v
	return nil
}
