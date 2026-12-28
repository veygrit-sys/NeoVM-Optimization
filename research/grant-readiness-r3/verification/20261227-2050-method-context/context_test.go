package neo

import (
	"bytes"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/nspcc-dev/neo-go/pkg/smartcontract/scparser"
	"github.com/nspcc-dev/neo-go/pkg/util/bitfield"
	"github.com/nspcc-dev/neo-go/pkg/vm/opcode"
)

type input struct {
	script  []byte
	methods bitfield.Field
}

func evaluate(x input) string {
	err := scparser.IsScriptCorrect(x.script, x.methods)
	if err == nil {
		return ""
	}
	return err.Error()
}

func reference(xs []input) []string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = evaluate(x)
	}
	return out
}

func cached(xs []input, useMethods bool) []string {
	out := make([]string, len(xs))
	for i, x := range xs {
		matched := false
		for _, distance := range []int{1, 2, 16} {
			if i < distance {
				continue
			}
			old := xs[i-distance]
			if bytes.Equal(old.script, x.script) && (!useMethods || slices.Equal(old.methods, x.methods)) {
				out[i] = out[i-distance]
				matched = true
				break
			}
		}
		if !matched {
			out[i] = evaluate(x)
		}
	}
	return out
}

func fixture(n, variant int) []input {
	out := make([]input, n)
	for i := range out {
		build := i
		if variant != 0 {
			build %= 2
		}
		code := []byte{byte(opcode.PUSHDATA1), 2, byte(build), byte(build >> 8), byte(opcode.RET)}
		m := bitfield.New(len(code))
		if variant == 2 && (i/2)%2 == 1 {
			m.Set(1) // Operand; not an instruction boundary.
		} else {
			m.Set(4)
		}
		out[i] = input{code, m}
	}
	return out
}

func TestExactContext(t *testing.T) {
	observations, incorrect := 0, 0
	for kind := 0; kind < 3; kind++ {
		x := fixture(96, kind)
		for end := 0; end <= len(x); end++ {
			prefix := x[:end]
			want := reference(prefix)
			if !reflect.DeepEqual(cached(prefix, true), want) {
				t.Fatalf("exact context: kind=%d end=%d", kind, end)
			}
			for i, got := range cached(prefix, false) {
				if got != want[i] {
					incorrect++
				}
			}
			observations += len(prefix)
		}
	}
	if incorrect == 0 {
		t.Fatal("missing context negative control")
	}
	t.Logf("prefix observations=%d mismatches_ignoring_methods=%d", observations, incorrect)
}

var result []string

func BenchmarkContext(b *testing.B) {
	for kind := 0; kind < 3; kind++ {
		data := fixture(256, kind)
		b.Run(fmt.Sprintf("case%d/base", kind), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				result = reference(data)
			}
		})
		b.Run(fmt.Sprintf("case%d/exact", kind), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				result = cached(data, true)
			}
		})
	}
}
