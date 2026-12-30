package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const priceCalc = `package a;
@Service
public class OrderPriceCalculator {
    private final Rates rates;
    public OrderPriceCalculator(Rates rates) { this.rates = rates; }
    @Override
    public void renderPriceLabel() { }
    @Override public void renderTaxLabel() { }
    public BigDecimal calculateTotalWithTax(Order o) { return applyDiscountRate(o); }
    private static <T extends Number> BigDecimal applyDiscountRate(
            Order o, T x) {
        return new BigDecimal(1);
    }
    public Long getOrderId() { return null; }
}
`

func TestMethods(t *testing.T) {
	var got []string
	for _, m := range methods("X.java", priceCalc) {
		got = append(got, m.name)
	}
	if g := strings.Join(got, ","); g != "calculateTotalWithTax,applyDiscountRate" {
		t.Fatalf("got %s", g)
	}
	if m := methods("X.kt", "class X { override fun closeAllQuietly() {}\n fun sendWelcomeMail(u: User) = 1 }"); len(m) != 1 || m[0].name != "sendWelcomeMail" {
		t.Fatalf("kotlin %v", m)
	}
}

func TestSimilarTo(t *testing.T) {
	files := []srcFile{
		{"src/main/java/a/OrderPriceCalculator.java", priceCalc},
		{"src/main/java/a/OrderRepository.java", "interface OrderRepository {}"},
		{"src/main/java/a/HTTPClientHelper.java", "class HTTPClientHelper {}"},
	}
	for _, c := range []struct{ class, method, text, want string }{
		{"InvoicePriceCalculator", "", "", "OrderPriceCalculator"},
		{"Billing", "computeTotalWithTax", "", "OrderPriceCalculator"},
		{"HttpClientUtils", "", "", "HTTPClientHelper"},
		{"OrderController", "", "", ""},
		{"Order", "", "", ""},
		{"JpaOrderPriceRepository", "", "", ""},
		{"OrderPriceCalculatorService", "", "", "OrderPriceCalculator"},
		{"InvoicePriceCalculator", "", "class X extends OrderPriceCalculator {}", ""},
	} {
		got := strings.Join(similarTo(files, c.class, []string{c.method}, "", c.text), "|")
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%+v: got %q", c, got)
		}
	}
}

func TestSimilarHook(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CLAUDE_PROJECT_DIR", dir)
	old := filepath.Join(dir, "src/main/java/a/OrderPriceCalculator.java")
	os.MkdirAll(filepath.Dir(old), 0o755)
	os.WriteFile(old, []byte(priceCalc), 0o644)
	run := func(path string) string {
		in, _ := json.Marshal(map[string]any{"tool_input": map[string]string{"file_path": filepath.Join(dir, path), "content": "class X {}"}})
		var out bytes.Buffer
		if code := similarHook(bytes.NewReader(in), &out); code != 0 {
			t.Fatalf("exit %d", code)
		}
		return out.String()
	}
	if got := run("src/main/java/b/InvoicePriceCalculator.java"); !strings.Contains(got, `"hookEventName":"PreToolUse"`) || !strings.Contains(got, "OrderPriceCalculator [service]") {
		t.Fatalf("got %s", got)
	}
	for _, p := range []string{"src/main/java/a/OrderPriceCalculator.java", "src/test/java/b/InvoicePriceCalculatorTest.java", "README.md"} {
		if got := run(p); got != "" {
			t.Errorf("%s must stay silent, got %s", p, got)
		}
	}
	var out bytes.Buffer
	if similarHook(strings.NewReader("not json"), &out) != 0 || out.Len() != 0 {
		t.Error("bad input must stay silent")
	}
}
