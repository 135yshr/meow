; sign: ensures result >= -1
(set-logic QF_BV)
(declare-const x (_ BitVec 64))
(define-fun r_1 () (_ BitVec 64) (ite (= x (_ bv0 64)) (_ bv0 64) (_ bv1 64)))
(define-fun result () (_ BitVec 64) (ite (bvslt x (_ bv0 64)) (_ bv18446744073709551615 64) r_1))
(assert (not (bvsge result (_ bv18446744073709551615 64))))
(check-sat)

; sign: ensures result <= 1
(set-logic QF_BV)
(declare-const x (_ BitVec 64))
(define-fun r_1 () (_ BitVec 64) (ite (= x (_ bv0 64)) (_ bv0 64) (_ bv1 64)))
(define-fun result () (_ BitVec 64) (ite (bvslt x (_ bv0 64)) (_ bv18446744073709551615 64) r_1))
(assert (not (bvsle result (_ bv1 64))))
(check-sat)

