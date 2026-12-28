package neo

import (
	"fmt"
	nio "github.com/nspcc-dev/neo-go/pkg/io"
	"github.com/nspcc-dev/neo-go/pkg/vm"
	"github.com/nspcc-dev/neo-go/pkg/vm/emit"
	"github.com/nspcc-dev/neo-go/pkg/vm/opcode"
	"math/big"
	"testing"
)

func script(x int64, k int, compact bool) []byte {
	w := nio.NewBufBinWriter()
	emit.Int(w.BinWriter, x)
	if !compact {
		for j := 0; j < k; j++ {
			emit.Opcodes(w.BinWriter, opcode.PUSH0, opcode.ADD)
		}
	}
	emit.Opcodes(w.BinWriter, opcode.RET)
	return w.Bytes()
}
func execute(s []byte) (*big.Int, error) {
	v := vm.New()
	v.Load(s)
	if err := v.Run(); err != nil {
		return nil, err
	}
	if v.Estack().Len() != 1 {
		return nil, fmt.Errorf("stack size")
	}
	return v.Estack().Pop().BigInt(), nil
}
func TestEquivalent(t *testing.T) {
	for _, x := range []int64{-9223372036854775808, -65536, -17, -1, 0, 1, 16, 17, 65536, 9223372036854775807} {
		for _, k := range []int{0, 1, 8, 64, 256} {
			a, e := execute(script(x, k, false))
			if e != nil {
				t.Fatal(e)
			}
			b, e := execute(script(x, k, true))
			if e != nil || a.Cmp(b) != 0 || b.Cmp(big.NewInt(x)) != 0 {
				t.Fatalf("mismatch %d %d %v", x, k, e)
			}
		}
	}
}
func BenchmarkVM(b *testing.B) {
	for _, k := range []int{1, 8, 64, 256} {
		for _, compact := range []bool{false, true} {
			b.Run(fmt.Sprintf("k%d/compact=%t", k, compact), func(b *testing.B) {
				s := script(42, k, compact)
				b.ReportAllocs()
				b.ReportMetric(float64(len(s)), "script_bytes")
				for i := 0; i < b.N; i++ {
					if _, err := execute(s); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
