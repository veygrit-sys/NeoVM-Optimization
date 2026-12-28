package neo

import (
	"bytes"
	"fmt"
	"math/rand"
	"reflect"
	"testing"
)

func reuse(s [][]byte) []string {
	r := make([]string, len(s))
	for i, x := range s {
		switch {
		case i >= 2 && bytes.Equal(s[i-2], x):
			r[i] = r[i-2]
		case i >= 16 && bytes.Equal(s[i-16], x):
			r[i] = r[i-16]
		default:
			r[i] = verdict(x)
		}
	}
	return r
}
func selectBatch(s [][]byte) []string {
	for i := 2; i < len(s) && i < 8; i++ {
		if bytes.Equal(s[i], s[i-2]) {
			return reuse(s)
		}
	}
	return baseBatch(s)
}
func groups(t testing.TB) map[string][][]byte {
	a := realScripts(t)
	m := map[string][][]byte{}
	for _, n := range []int{1, 4, 16} {
		var b [][]byte
		for j := 0; j < n; j++ {
			b = append(b, a...)
		}
		m[fmt.Sprint(n)] = b
	}
	for i := 0; i < 256; i++ {
		m["unique"] = append(m["unique"], []byte{0x0c, 1, byte(i)})
	}
	return m
}
func TestReuse(t *testing.T) {
	count := 0
	check := func(x [][]byte) {
		if !reflect.DeepEqual(baseBatch(x), reuse(x)) || !reflect.DeepEqual(baseBatch(x), selectBatch(x)) {
			t.Fatal("verdict")
		}
		count += len(x)
	}
	for _, x := range groups(t) {
		check(x)
	}
	r := rand.New(rand.NewSource(737))
	for j := 0; j < 1000; j++ {
		x := make([][]byte, r.Intn(129))
		for i := range x {
			v := make([]byte, r.Intn(40))
			r.Read(v)
			if i > 0 && r.Intn(2) == 0 {
				v = x[r.Intn(i)]
			}
			x[i] = v
		}
		check(x)
	}
	t.Log("observations", count)
}

var sinkR []string

func BenchmarkReuse(b *testing.B) {
	m := groups(b)
	for _, k := range []string{"1", "4", "16", "unique"} {
		for i, f := range []func([][]byte) []string{baseBatch, cachedBatch, reuse, selectBatch} {
			b.Run(k+"/"+[]string{"base", "map", "reuse", "guard"}[i], func(b *testing.B) {
				x := m[k]
				b.ReportAllocs()
				b.ResetTimer()
				for j := 0; j < b.N; j++ {
					sinkR = f(x)
				}
			})
		}
	}
}

func BenchmarkMisleadingPrefix(b *testing.B) {
	x := groups(b)["unique"]
	x[2] = x[0]
	if !reflect.DeepEqual(selectBatch(x), baseBatch(x)) {
		b.Fatal("mismatch")
	}
	for i, f := range []func([][]byte) []string{baseBatch, selectBatch} {
		b.Run([]string{"base", "guard"}[i], func(b *testing.B) {
			b.ReportAllocs()
			for j := 0; j < b.N; j++ {
				sinkR = f(x)
			}
		})
	}
}
