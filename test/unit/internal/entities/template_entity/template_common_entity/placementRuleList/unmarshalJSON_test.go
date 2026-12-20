package placementRuleList_test

import (
	"encoding/json"
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/entities/template_entity/template_common_entity"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWhenDataIsSingleObject_WrapsRuleIntoSingleElementList(t *testing.T) {
	t.Parallel()
	// Arrange
	ruleType := gofakeit.Word()
	data := []byte(`{"type":"` + ruleType + `","args":["0"],"targetMin":0.2,"targetMax":0.3,"weight":2}`)
	expected := template_common_entity.PlacementRuleList{
		{Type: ruleType, Args: []any{"0"}, TargetMin: 0.2, TargetMax: 0.3, Weight: 2},
	}
	var list template_common_entity.PlacementRuleList

	// Act
	err := json.Unmarshal(data, &list)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expected, list)
}

func TestWhenDataIsArray_DecodesEveryRule(t *testing.T) {
	t.Parallel()
	// Arrange
	data := []byte(`[{"type":"Road","args":[],"weight":1},{"type":"Crossroads","args":["1"],"target":0.5,"weight":3}]`)
	expected := template_common_entity.PlacementRuleList{
		{Type: "Road", Args: []any{}, Weight: 1},
		{Type: "Crossroads", Args: []any{"1"}, Target: 0.5, Weight: 3},
	}
	var list template_common_entity.PlacementRuleList

	// Act
	err := json.Unmarshal(data, &list)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, expected, list)
}

func TestWhenDataIsNull_SetsListToNil(t *testing.T) {
	t.Parallel()
	// Arrange
	list := template_common_entity.PlacementRuleList{{Type: gofakeit.Word()}}

	// Act
	err := list.UnmarshalJSON([]byte("null"))

	// Assert
	require.NoError(t, err)
	assert.Nil(t, list)
}

func TestWhenDataIsEmpty_SetsListToNil(t *testing.T) {
	t.Parallel()
	// Arrange
	list := template_common_entity.PlacementRuleList{{Type: gofakeit.Word()}}

	// Act
	err := list.UnmarshalJSON([]byte{})

	// Assert
	require.NoError(t, err)
	assert.Nil(t, list)
}

func TestWhenSingleObjectHasInvalidFieldType_ReturnsError(t *testing.T) {
	t.Parallel()
	// Arrange
	data := []byte(`{"weight":"notANumber"}`)
	var list template_common_entity.PlacementRuleList

	// Act
	err := json.Unmarshal(data, &list)

	// Assert
	assert.Error(t, err)
}

func TestWhenArrayElementHasInvalidFieldType_ReturnsError(t *testing.T) {
	t.Parallel()
	// Arrange
	data := []byte(`[{"weight":"notANumber"}]`)
	var list template_common_entity.PlacementRuleList

	// Act
	err := json.Unmarshal(data, &list)

	// Assert
	assert.Error(t, err)
}

func TestWhenSingleObjectListIsEncoded_EmitsArray(t *testing.T) {
	t.Parallel()
	// Arrange
	var list template_common_entity.PlacementRuleList
	require.NoError(t, json.Unmarshal([]byte(`{"type":"MainObject","args":["0"],"weight":2}`), &list))

	// Act
	encoded, err := json.Marshal(list)

	// Assert
	require.NoError(t, err)
	assert.JSONEq(t, `[{"type":"MainObject","args":["0"],"weight":2}]`, string(encoded))
}
