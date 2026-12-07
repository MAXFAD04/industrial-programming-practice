package work

import "testing"

var Sink int

func TestFib(t *testing.T) {
	for _, tc := range []struct{ n, want int }{{0, 0}, {1, 1}, {2, 1}, {10, 55}, {20, 6765}, {30, 832040}} {
		if got := Fib(tc.n); got != tc.want {
			t.Fatalf("Fib(%d)=%d want %d", tc.n, got, tc.want)
		}
		if got := FibFast(tc.n); got != tc.want {
			t.Fatalf("FibFast(%d)=%d want %d", tc.n, got, tc.want)
		}
	}
}
func TestAlgorithmsAgree(t *testing.T) {
	for n := 0; n <= 25; n++ {
		if Fib(n) != FibFast(n) {
			t.Fatalf("n=%d", n)
		}
	}
}
func BenchmarkFib(b *testing.B) {
	result := 0
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		result = Fib(30)
	}
	Sink = result
}
func BenchmarkFibFast(b *testing.B) {
	result := 0
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		result = FibFast(30)
	}
	Sink = result
}
