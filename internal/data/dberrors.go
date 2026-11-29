package data

import (
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
)

func isSpecificConstraintViolation(err error, constraint string) bool {
	constraintErr := pq.As(err, pqerror.UniqueViolation)

	if constraintErr == nil {
		return false
	}

	return constraintErr.Constraint == constraint
}
