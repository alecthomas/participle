package participle_test

import (
	"testing"

	require "github.com/alecthomas/assert/v2"
	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/ebnf"
)

type fragmentValue interface{ fragmentValue() }
type fragmentWord struct {
	Text string `@Ident`
}
type fragmentNumber struct {
	N int `@Int`
}

func (fragmentWord) fragmentValue()   {}
func (fragmentNumber) fragmentValue() {}

func TestParserForProductionGrammar(t *testing.T) {
	type document struct {
		Body fragmentValue `"begin" @@`
	}
	type absent interface{ absent() }
	union := participle.Union[fragmentValue](fragmentWord{}, fragmentNumber{})
	p := mustTestParser[document](t, union)
	const wordGrammar = `FragmentWord = <ident> .`
	const valueGrammar = `FragmentValue = FragmentWord | FragmentNumber .
FragmentWord = <ident> .
FragmentNumber = <int> .`
	const documentGrammar = `Document = "begin" FragmentValue .` + "\n" + valueGrammar

	t.Run("struct production", func(t *testing.T) {
		word, err := participle.ParserForProduction[fragmentWord](p)
		require.NoError(t, err)
		got, err := word.ParseString("", "hello")
		require.NoError(t, err)
		require.Equal(t, &fragmentWord{Text: "hello"}, got)
		require.Equal(t, wordGrammar, word.String())
	})
	t.Run("union production", func(t *testing.T) {
		value, err := participle.ParserForProduction[fragmentValue](p)
		require.NoError(t, err)
		got, err := value.ParseString("", "42")
		require.NoError(t, err)
		require.Equal(t, fragmentValue(fragmentNumber{N: 42}), *got)
		require.Equal(t, valueGrammar, value.String())
		_, err = ebnf.ParseString(value.String())
		require.NoError(t, err)
	})
	t.Run("union root", func(t *testing.T) {
		require.Equal(t, valueGrammar, mustTestParser[fragmentValue](t, union).String())
	})
	t.Run("absent interface", func(t *testing.T) {
		_, err := participle.ParserForProduction[absent](p)
		require.Error(t, err)
		require.Contains(t, err.Error(), ".absent")
	})
	require.Equal(t, documentGrammar, p.String())
}
