import Std
namespace NeoBatch
variable {K V : Type} [DecidableEq K]
def lookup (k : K) : List (K × V) → Option V
  | [] => none
  | (a,b)::xs => if k = a then some b else lookup k xs
def sound (f : K → V) (xs : List (K × V)) : Prop :=
  ∀ p ∈ xs, p.2 = f p.1
theorem lookup_sound (f : K → V) (xs : List (K × V))
    (h : sound f xs) (k : K) (v : V) (e : lookup k xs = some v) : v = f k := by
  induction xs with
  | nil => simp [lookup] at e
  | cons p xs ih =>
    rcases p with ⟨a,b⟩
    by_cases he : k = a
    · subst a
      simp [lookup] at e
      subst v
      exact h (k,b) (by simp)
    · apply ih
      · intro p hp
        exact h p (by simp [hp])
      · simpa [lookup, he] using e
def batch (f : K → V) (cache : List (K × V)) : List K → List V
  | [] => []
  | k::ks =>
    match lookup k cache with
    | some v => v :: batch f cache ks
    | none => f k :: batch f ((k,f k)::cache) ks
theorem batch_correct (f : K → V) (keys : List K) (cache : List (K × V))
    (h : sound f cache) : batch f cache keys = keys.map f := by
  induction keys generalizing cache with
  | nil => rfl
  | cons k ks ih =>
    cases e : lookup k cache with
    | none =>
      have hs : sound f ((k,f k)::cache) := by
        intro p hp
        simp at hp
        rcases hp with rfl | hp
        · rfl
        · exact h p hp
      simp [batch, e, ih _ hs]
    | some v =>
      have hv := lookup_sound f cache h k v e
      simp [batch, e, hv, ih _ h]
theorem empty_cache_correct (f : K → V) (keys : List K) :
    batch f [] keys = keys.map f := by
  apply batch_correct
  simp [sound]
#print axioms empty_cache_correct
end NeoBatch
