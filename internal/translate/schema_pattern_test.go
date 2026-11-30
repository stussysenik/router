package translate

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Anthropic accepts ordinary JSON Schema regex constraints. Only lookaround is
// rejected, so a plain pattern must survive the Anthropic emit unchanged.
func TestAnthropicSchemaKeepsSupportedPattern(t *testing.T) {
	body := []byte(`{"model":"claude-sonnet-4-5","messages":[{"role":"user","content":"hi"}],"tools":[{
		"name":"CodeTool","input_schema":{"type":"object","properties":{"code":{"type":"string","pattern":"^[a-z]+$"}}}
	}]}`)
	env, err := ParseAnthropic(body)
	require.NoError(t, err)

	prep, err := env.PrepareAnthropic(nil, EmitOptions{TargetModel: "claude-opus-4-7"})
	require.NoError(t, err)

	assert.Contains(t, string(prep.Body), `"pattern":"^[a-z]+$"`)
}
