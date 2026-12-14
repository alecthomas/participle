package participle_test

import (
	"testing"

	"github.com/alecthomas/assert/v2"

	"github.com/alecthomas/participle/v2"
)

type unionTest interface{ unionTest() }

type unionValue struct {
	V string `@Ident`
}

func (unionValue) unionTest() {}

type unionPointer struct {
	V string `@String`
}

func (*unionPointer) unionTest() {}

type unionGrammar struct {
	U unionTest `@@`
}

func TestUnionMatchesSecondPointerMember(t *testing.T) {
	p, err := participle.Build[unionGrammar](participle.Union[unionTest](unionValue{}, &unionPointer{}))
	assert.NoError(t, err)
	got, err := p.ParseString("", `"x"`)
	assert.NoError(t, err)
	assert.Equal(t, &unionGrammar{U: &unionPointer{V: `"x"`}}, got)
}

func TestUnionMatchesSecondValueMember(t *testing.T) {
	p, err := participle.Build[unionGrammar](participle.Union[unionTest](&unionPointer{}, unionValue{}))
	assert.NoError(t, err)
	got, err := p.ParseString("", `x`)
	assert.NoError(t, err)
	assert.Equal(t, &unionGrammar{U: unionValue{V: `x`}}, got)
}
