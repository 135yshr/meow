; abs: ensures result >= 0
(set-logic QF_BV)
(declare-const x (_ BitVec 64))
(define-fun result () (_ BitVec 64) (ite (bvslt x (_ bv0 64)) (bvneg x) x))
(assert (bvsgt x (_ bv9223372036854775809 64)))
(assert (not (bvsge result (_ bv0 64))))
(check-sat)

