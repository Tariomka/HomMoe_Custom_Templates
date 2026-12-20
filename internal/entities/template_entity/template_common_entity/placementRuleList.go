package template_common_entity

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
)

// PlacementRuleList accepts either a single PlacementRule object or an array of them.
// The "Sprint" template declares a mandatory item's `rules` as a single object rather
// than an array; this wrapper transparently normalizes that case. Marshal always
// re-emits an array.
type PlacementRuleList []PlacementRule

// UnmarshalJSONFrom allows decoding from either `{...}` or `[{...}, ...]`.
func (this *PlacementRuleList) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	if decoder.PeekKind() != '{' {
		var list []PlacementRule
		if err := json.UnmarshalDecode(decoder, &list); err != nil {
			return err
		}
		*this = list

		return nil
	}

	var single PlacementRule
	if err := json.UnmarshalDecode(decoder, &single); err != nil {
		return err
	}
	*this = []PlacementRule{single}

	return nil
}

// UnmarshalJSON is the byte-slice entry point for decoders that do not use
// UnmarshalJSONFrom, which takes precedence wherever both are available.
func (this *PlacementRuleList) UnmarshalJSON(data []byte) error {
	if len(data) == 0 {
		*this = nil

		return nil
	}

	return this.UnmarshalJSONFrom(jsontext.NewDecoder(bytes.NewReader(data)))
}
