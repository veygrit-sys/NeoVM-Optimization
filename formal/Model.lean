import Std
-- Mathematical stack value model, after budget/type checks; no gas equivalence.
def pad (x : Int) : Nat → Int
  | 0 => x
  | n+1 => pad x n + 0
theorem pad_identity (x : Int) (n : Nat) : pad x n = x := by
  induction n with
  | zero => rfl
  | succ n ih => simp [pad, ih]
