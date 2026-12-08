package ops

// The values of the contract's extensible enumerations (contract/openapi.yaml: PersonProblem, CompanyProblem,
// FormStatus); generated code has no constants for x-extensible-enum, so they are here, checked against the
// contract by TestEnumsMatchContract.
const (
	ProblemEmpty          = "empty"
	ProblemAmbiguousSplit = "ambiguous_split"
	ProblemNoSplit        = "no_split"
	ProblemNoReading      = "no_reading"
	ProblemNoLegalForm    = "no_legal_form"
	ProblemNoTradeName    = "no_trade_name"
)

// Enums lists them by the contract schema they belong to (contract/openapi.yaml).
func Enums() map[string][]string {
	return map[string][]string{
		"PersonProblem":  {ProblemEmpty, ProblemAmbiguousSplit, ProblemNoSplit, ProblemNoReading},
		"CompanyProblem": {ProblemEmpty, ProblemNoLegalForm, ProblemNoTradeName},
		"FormCategory": {
			"limited_liability", "joint_stock", "public_joint_stock", "private_joint_stock", "corporation",
			"general_partnership", "limited_partnership", "limited_liability_partnership", "single_owner",
			"sole_proprietorship", "free_zone", "cooperative", "company",
		},
	}
}
