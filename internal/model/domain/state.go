package domain

import "fmt"

func CanTransition(from, to string) bool {
	switch from {
	case "registered":
		return to == "evaluating" || to == "retired"
	case "evaluating":
		return to == "evaluated" || to == "rejected"
	case "evaluated":
		return to == "approved" || to == "rejected"
	case "approved":
		return to == "candidate" || to == "rollback" || to == "retired" || to == "rejected"
	case "candidate":
		return to == "champion" || to == "approved" || to == "retired"
	case "champion":
		return to == "rollback" || to == "retired"
	case "rollback":
		return to == "candidate" || to == "retired"
	}
	return false
}
func Transition(v *Version, next string) error {
	if !CanTransition(v.Status, next) {
		return fmt.Errorf("invalid transition %s -> %s", v.Status, next)
	}
	v.Status = next
	return nil
}
func IsDeployable(v Version) bool {
	return v.Status == "approved" || v.Status == "candidate" || v.Status == "champion"
}
func IsTerminal(v Version) bool { return v.Status == "retired" || v.Status == "rejected" }
func RoleAllowed(role string) bool {
	return role == "candidate" || role == "champion" || role == "rollback"
}
func DecisionAllowed(decision string) bool { return decision == "approved" || decision == "rejected" }
