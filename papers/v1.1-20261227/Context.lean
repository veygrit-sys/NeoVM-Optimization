import Std
namespace ParserContext
theorem reuse_key {Script Context Result : Type}
    (parse : Script → Context → Result) (a b : Script) (x y : Context)
    (code : a = b) (context : x = y) :
    parse a x = parse b y := by cases code; cases context; rfl

theorem code_only_insufficient :
    (fun (_ : Nat) (methodBoundary : Bool) => methodBoundary) 7 false ≠
    (fun (_ : Nat) (methodBoundary : Bool) => methodBoundary) 7 true := by decide

#print axioms reuse_key
#print axioms code_only_insufficient
end ParserContext
