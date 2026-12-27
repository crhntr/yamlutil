package yamlconv_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/crhntr/yamlutil/yamlconv"
)

func TestToJSON(t *testing.T) {
	t.Run("nil node", func(t *testing.T) {
		require.NotPanics(t, func() {
			_, _ = yamlconv.ToJSON(nil, nil)
		})
	})

	t.Run("unknown node kind", func(t *testing.T) {
		node := &yaml.Node{Kind: yaml.Kind(99)}
		require.NotPanics(t, func() {
			_, err := yamlconv.ToJSON(nil, node)
			assert.Error(t, err)
		})
	})

	t.Run("mapping with a key missing its value", func(t *testing.T) {
		node := &yaml.Node{
			Kind: yaml.MappingNode,
			Content: []*yaml.Node{
				{Kind: yaml.ScalarNode, Tag: "!!str", Value: "orphan"},
			},
		}
		require.NotPanics(t, func() {
			_, err := yamlconv.ToJSON(nil, node)
			assert.Error(t, err)
		})
	})

	t.Run("multiple documents", func(t *testing.T) {
		node := &yaml.Node{
			Kind: yaml.DocumentNode,
			Content: []*yaml.Node{
				{Kind: yaml.ScalarNode, Tag: "!!int", Value: "1"},
				{Kind: yaml.ScalarNode, Tag: "!!int", Value: "2"},
			},
		}
		_, err := yamlconv.ToJSON(nil, node)
		assert.Error(t, err)
	})

	for _, tt := range []struct {
		Name,
		inYAML, outJSON string
	}{
		{
			Name:   "empty",
			inYAML: ` `, outJSON: "{}",
		},
		{
			Name: "list",
			inYAML: `---
- apple
- banana
`, outJSON: `["apple","banana"]`,
		},
		{
			Name: "null values",
			inYAML: `---
-
-
`, outJSON: `[null,null]`,
		},
		{
			Name:   "empty array",
			inYAML: `[]`, outJSON: `[]`,
		},
		{
			Name:   "empty curly map",
			inYAML: `{}`, outJSON: `{}`,
		},
		{
			Name:   "empty document",
			inYAML: `---`, outJSON: `{}`,
		},
		{
			Name: "maps",
			inYAML: `---
value: x
emptyMap: {}
mapWithValue: {x: y}
`, outJSON: `{"value":"x","emptyMap":{},"mapWithValue":{"x":"y"}}`,
		},
		{
			Name: "map with quoted keys",
			inYAML: `---
"key1": 0
'key2': 0
key3: 0
`, outJSON: `{"key1":0,"key2":0,"key3":0}`,
		},
		{
			Name: "floats at the exponent notation threshold",
			inYAML: `---
- 100000000000000000000.0
- 1000000000000000000000.0
- -1250000000000000000000.00
`, outJSON: `[100000000000000000000.0,1e+21,-1.25e+21]`,
		},
		{
			Name: "some zeros",
			inYAML: `---
- 0
- 0.0
- 0.00000000
`, outJSON: `[0,0.0,0.0]`,
		},
		{
			Name: "mixed integers and floats",
			inYAML: `---
- 1
- 1.1
- 1.0
`, outJSON: `[1,1.1,1.0]`,
		},
		{
			Name: "some other type",
			inYAML: `---
didItHappen: true
`, outJSON: `{"didItHappen":true}`,
		},
		{
			Name: "alias",
			inYAML: `---
x: &val 4
y: *val
`, outJSON: `{"x":4,"y":4}`,
		},
		{
			Name: "embedded",
			inYAML: `---
x:
  y: 5
`, outJSON: `{"x":{"y":5}}`,
		},
		{
			Name: "single space indent",
			inYAML: `---
x:
 y:
  z: 7
`, outJSON: `{"x":{"y":{"z":7}}}`,
		},
		{
			Name:   "key with control character",
			inYAML: `"a\vb": 1`, outJSON: `{"a\u000bb":1}`,
		},
		{
			Name: "non-decimal integers",
			inYAML: `---
- 0x1F
- 0o17
- 1_000
- +5
`, outJSON: `[31,15,1000,5]`,
		},
		{
			Name:   "large unsigned integer",
			inYAML: `x: 18446744073709551615`, outJSON: `{"x":18446744073709551615}`,
		},
		{
			Name:    "tagged binary",
			inYAML:  `picture: !!binary ` + somePNG,
			outJSON: `{"picture":"` + somePNG + `"}`,
		},
	} {
		t.Run(tt.Name, func(t *testing.T) {
			var n yaml.Node
			err := yaml.Unmarshal([]byte(tt.inYAML), &n)
			require.NoError(t, err)
			out, err := yamlconv.ToJSON(nil, &n)
			assert.NoError(t, err)
			assert.Equal(t, tt.outJSON, string(out))
		})
	}
}

const (
	somePNG = `iVBORw0KGgoAAAANSUhEUgAAAQAAAAEAAQMAAABmvDolAAAAA1BMVEW10NBjBBbqAAAAH0lEQVRoge3BAQ0AAADCoPdPbQ43oAAAAAAAAAAAvg0hAAABmmDh1QAAAABJRU5ErkJggg==`
)
