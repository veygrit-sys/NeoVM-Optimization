import Std
namespace BoundedReuse
variable {K V : Type} [DecidableEq K]
def step (f : K → V) (k : K) (a b : Option (K × V)) : V :=
  match a with
  | some (x,v) => if x = k then v else fallback f k b
  | none => fallback f k b
where
  fallback (f : K → V) (k : K) : Option (K × V) → V
    | some (y,w) => if y = k then w else f k
    | none => f k
def sound (f : K → V) (a : Option (K × V)) : Prop :=
  ∀ x v, a = some (x,v) → v = f x
theorem step_correct (f : K → V) (k : K) (a b : Option (K × V))
    (ha : sound f a) (hb : sound f b) : step f k a b = f k := by
  have aux : step.fallback f k b = f k := by
    cases b with
    | none => rfl
    | some p =>
      rcases p with ⟨y,w⟩
      simp [step.fallback, hb y w rfl]
      intro h
      rw [h]
  cases a with
  | none => exact aux
  | some p =>
    rcases p with ⟨x,v⟩
    simp [step, ha x v rfl, aux]
    intro h
    rw [h]
#print axioms step_correct
end BoundedReuse
