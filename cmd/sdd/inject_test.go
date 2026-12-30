package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestRegressionTestsAndNames(t *testing.T) {
	main := []srcFile{
		{"m/src/main/java/a/Tax.java", "package a; class Tax {}"},
		{"m/src/main/java/a/Quote.java", "package a; class Quote { Tax t; }"},
		{"m/src/main/java/a/Other.java", "package a; class Other {}"},
	}
	tests := []srcFile{
		{"m/src/test/java/x/TaxTest.java", "package x;\nclass TaxTest { @Test void a() { new Tax(); } }"},
		{"m/src/test/java/a/QuoteTest.java", "package a;\nclass QuoteTest { @ParameterizedTest void a() { new Quote(); } }"},
		{"m/src/test/java/a/TaxIT.java", "package a;\nclass TaxIT { @Test void a() { new Tax(); } }"},
		{"m/src/test/java/a/Fixtures.java", "package a;\nclass Fixtures { Tax t; }"},
		{"m/src/test/java/a/OtherTest.java", "package a;\nclass OtherTest { @Test void a() { new Other(); } }"},
	}
	ch := map[string]*fileChange{"m/src/main/java/a/Tax.java": {all: true}}
	inMain, inTests := changeRefs(ch, main, tests)
	got := testClasses(regressionTests(ch, tests, inMain, inTests))
	if want := []string{"a.QuoteTest", "x.TaxTest"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	ch["m/src/test/java/a/OtherTest.java"] = &fileChange{all: true}
	if got := testClasses(regressionTests(ch, tests, inMain, inTests)); len(got) != 3 {
		t.Fatalf("a changed test belongs to the regression, got %v", got)
	}
}

func TestPitInitQuotes(t *testing.T) {
	s := pitInit([]string{"a.Tax*"}, []string{"x.TaxTest"}, []string{`C:\it's`})
	for _, want := range []string{`['a.Tax*']`, `['x.TaxTest']`, `['C:\\it\'s']`} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %s in\n%s", want, s)
		}
	}
}
