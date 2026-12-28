package neo

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"reflect"
	"testing"

	"github.com/nspcc-dev/neo-go/pkg/smartcontract/scparser"
	"github.com/nspcc-dev/neo-go/pkg/smartcontract/trigger"
	"github.com/nspcc-dev/neo-go/pkg/vm"
	"github.com/nspcc-dev/neo-go/pkg/vm/opcode"
)

func verdict(s []byte) string {
	e := scparser.IsScriptCorrect(s, nil)
	if e != nil {
		return e.Error()
	}
	return ""
}

// Exact immutable byte keys, local to a single batch. Both accept and reject
// outputs are preserved in their original positions. No chain-state caching.
func baseBatch(s [][]byte) []string {
	r := make([]string, len(s))
	for i, x := range s {
		r[i] = verdict(x)
	}
	return r
}
func cachedBatch(s [][]byte) []string {
	r := make([]string, len(s))
	cache := make(map[string]string)
	for i, x := range s {
		v, ok := cache[string(x)]
		if !ok {
			v = verdict(x)
			cache[string(x)] = v
		}
		r[i] = v
	}
	return r
}

type evidence struct {
	Blocks []struct {
		Height  int
		Scripts []struct{ Txid, Script string }
	}
}

func realScripts(t testing.TB) [][]byte {
	t.Helper()
	raw, e := os.ReadFile("live.json")
	if e != nil {
		t.Fatal(e)
	}
	var c evidence
	if e = json.Unmarshal(raw, &c); e != nil {
		t.Fatal(e)
	}
	var out [][]byte
	for _, b := range c.Blocks {
		for _, s := range b.Scripts {
			d, e := hex.DecodeString(s.Script)
			if e != nil {
				t.Fatal(e)
			}
			out = append(out, d)
		}
	}
	if len(out) == 0 {
		t.Fatal("no real scripts")
	}
	return out
}
func TestBatch(t *testing.T) {
	real := realScripts(t)
	distinct := map[string]bool{}
	bad := 0
	for _, s := range real {
		distinct[string(s)] = true
		if verdict(s) != "" {
			bad++
		}
	}
	rng := rand.New(rand.NewSource(69))
	cases := [][]byte{nil, {byte(opcode.PUSHINT8)}, {byte(opcode.JMP), 1}, {byte(opcode.PUSHDATA1), 8}}
	total := 0
	for i := 0; i < 30000; i++ {
		b := make([]byte, rng.Intn(64))
		rng.Read(b)
		cases = append(cases, b)
	}
	for _, seed := range [][][]byte{real, cases, append(append([][]byte{}, real...), cases...)} {
		for _, rep := range []int{1, 2, 10} {
			var input [][]byte
			for j := 0; j < rep; j++ {
				input = append(input, seed...)
			}
			rng.Shuffle(len(input), func(i, j int) { input[i], input[j] = input[j], input[i] })
			if !reflect.DeepEqual(baseBatch(input), cachedBatch(input)) {
				t.Fatal("mismatch")
			}
			total += len(input)
		}
	}
	t.Logf("real block witness/tx scripts=%d distinct=%d official structural rejects=%d; compared=%d (includes repeats and synthetic); mismatches=0", len(real), len(distinct), bad, total)
}

var batchSink []string

func BenchmarkAnalyze(b *testing.B) {
	real := realScripts(b)
	for _, rep := range []int{1, 4, 16} {
		var in [][]byte
		for j := 0; j < rep; j++ {
			in = append(in, real...)
		}
		for _, cache := range []bool{false, true} {
			b.Run(fmt.Sprintf("real_rep%d/cache=%t", rep, cache), func(b *testing.B) {
				b.ReportAllocs()
				b.ReportMetric(float64(len(in)), "scripts/op")
				for i := 0; i < b.N; i++ {
					if cache {
						batchSink = cachedBatch(in)
					} else {
						batchSink = baseBatch(in)
					}
				}
			})
		}
	}
}

// Isolated VM runs use the same official bytecode, price hook and limits.
// Reset is an upstream API, not a newly invented VM optimization.
type outcome struct {
	State string
	Gas   int64
	Stack string
	Error string
}

func runVM(v *vm.VM, s []byte, budget int64) outcome {
	v.SetPriceGetter(func(opcode.Opcode, *vm.OpcodePriceParams) int64 { return vm.FemtoGasPerDatoshi })
	v.SetGasLimit(budget)
	v.Load(s)
	err := v.Run()
	o := outcome{State: v.State().String(), Gas: v.GasConsumed()}
	if err != nil {
		o.Error = err.Error()
	}
	for i := 0; i < v.Estack().Len(); i++ {
		o.Stack += fmt.Sprintf("%v|", v.Estack().Peek(i).Value())
	}
	return o
}
func TestReset(t *testing.T) {
	v := vm.New()
	count := 0
	for _, k := range []int{0, 1, 8, 64, 256} {
		for _, x := range []int64{-100000, -1, 0, 1, 100000} {
			for _, lim := range []int64{1, 2, 3, 10, 1000} {
				for _, s := range [][]byte{script(x, k, false), {byte(opcode.ABORT)}, {byte(opcode.ADD)}, {byte(opcode.PUSHINT8)}} {
					want := runVM(vm.New(), s, lim)
					v.Reset(trigger.Application)
					got := runVM(v, s, lim)
					if got != want {
						t.Fatalf("mismatch %x %+v %+v", s, want, got)
					}
					count++
				}
			}
		}
	}
	t.Logf("fresh vs Reset %d executions, exact state, gas, stack and error", count)
}

var vmSink outcome

func BenchmarkReset(b *testing.B) {
	for _, k := range []int{0, 8, 64} {
		for _, reuse := range []bool{false, true} {
			b.Run(fmt.Sprintf("k%d/reuse=%t", k, reuse), func(b *testing.B) {
				s := script(42, k, false)
				v := vm.New()
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					if reuse {
						v.Reset(trigger.Application)
					} else {
						v = vm.New()
					}
					vmSink = runVM(v, s, 1000)
				}
			})
		}
	}
}
