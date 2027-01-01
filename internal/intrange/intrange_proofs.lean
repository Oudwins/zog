/-
Proofs of the contracts of package intrange.

go_verify cannot reason about shifts, so these turn each one into a division first.
-/
import internal.intrange.intrange_gen
open Go2Lean Std.WP
namespace internal.intrange

/-- Go's `n >> i` on an int64 divides by `2 ^ i` and rounds down. -/
theorem shr_toInt (n k : Int64) (i : Nat) (h : (k.toBitVec.smod 64).toNat = i) :
    (n >>> k).toInt = n.toInt / 2 ^ i := by
  show (n.toBitVec.sshiftRight' (k.toBitVec.smod 64)).toInt = _
  rw [BitVec.sshiftRight', h, BitVec.toInt_sshiftRight, Int.shiftRight_eq_div_pow]
  simp

/-- Replaces `bits` with each of the widths that the contracts permit. -/
theorem bits_cases {bits : UInt64}
    (h : (((bits.toNat : Int) = 8 ∨ (bits.toNat : Int) = 16) ∨ (bits.toNat : Int) = 32) ∨ (bits.toNat : Int) = 64) :
    bits = 8 ∨ bits = 16 ∨ bits = 32 ∨ bits = 64 := by
  simp only [← UInt64.toNat_inj, UInt64.reduceToNat]
  omega

theorem Fits.correct : Fits.spec := by
  intro n bits signed
  vcgen [Fits]
  all_goals
    rename_i hb hs hw
    have h1 := n.toInt_lt
    have h2 := n.le_toInt
    have s7 := shr_toInt n 7 7 (by decide)
    have s8 := shr_toInt n 8 8 (by decide)
    have s15 := shr_toInt n 15 15 (by decide)
    have s16 := shr_toInt n 16 16 (by decide)
    have s31 := shr_toInt n 31 31 (by decide)
    have s32 := shr_toInt n 32 32 (by decide)
    have s63 := shr_toInt n 63 63 (by decide)
    rcases bits_cases hb with rfl | rfl | rfl | rfl <;>
      simp [hs, ← Int64.toInt_inj, Int64.le_iff_toInt_le, s7, s8, s15, s16, s31, s32, s63] at hw ⊢ <;>
      omega
go_spec Fits.correct

theorem FitsUint.correct : FitsUint.spec := by
  intro n bits signed
  vcgen [FitsUint]
  all_goals
    rename_i hb hs hw
    -- simp leaves the cast in this form, which omega takes for another number
    have hc : (NatCast.natCast n.toNat : Int) = (n.toNat : Int) := rfl
    have hn := n.toNat_lt
    rcases bits_cases hb with rfl | rfl | rfl | rfl <;>
      simp [hs, ← UInt64.toNat_inj, Nat.shiftRight_eq_div_pow] at hw ⊢ <;>
      omega
go_spec FitsUint.correct

end internal.intrange
