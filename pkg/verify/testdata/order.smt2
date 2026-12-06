; order: ensures result == (a, b) || result == (b, a)
(set-logic QF_BV)
(declare-const a (_ BitVec 64))
(declare-const b (_ BitVec 64))
(define-fun result.0 () (_ BitVec 64) (ite (bvsle a b) a b))
(define-fun result.1 () (_ BitVec 64) (ite (bvsle a b) b a))
(assert (not (or (and (= result.0 a) (= result.1 b)) (and (= result.0 b) (= result.1 a)))))
(check-sat)

