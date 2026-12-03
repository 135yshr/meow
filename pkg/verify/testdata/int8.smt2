; f: ensures result >= x
(set-logic QF_BV)
(declare-const x (_ BitVec 8))
(define-fun result () (_ BitVec 8) x)
(assert (not (bvsge result x)))
(check-sat)

