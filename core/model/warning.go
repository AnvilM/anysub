package model

// WarningCode identifies the kind of a warning.
type WarningCode string

const (
	WarningLinkSkipped            WarningCode = "link-skipped"
	WarningDuplicateNode          WarningCode = "duplicate-node"
	WarningNodeUnsupported        WarningCode = "node-unsupported"
	WarningDNSFailed              WarningCode = "dns-failed"
	WarningResolveDNSEmptyHost    WarningCode = "resolve-dns-empty-host"
	WarningTLSInsecureUnsupported WarningCode = "tls-insecure-unsupported"
	WarningStepSkipped            WarningCode = "step-skipped"
	WarningUseNotFound            WarningCode = "use-not-found"
	WarningUseIgnored             WarningCode = "use-ignored"
	WarningSelectorPrefix         WarningCode = "selector-prefix"
	WarningNotValidated           WarningCode = "not-validated"
	WarningSelectionLost          WarningCode = "selection-lost"
	WarningScenarioNotApplied     WarningCode = "scenario-not-applied"
	WarningSourceSkipped          WarningCode = "source-skipped"
	WarningRefMissing             WarningCode = "ref-missing"
	WarningGroupEmpty             WarningCode = "group-empty"
	WarningSourceNotInBuild       WarningCode = "source-not-in-build"
)

// Warning reports a problem that does not stop a build.
type Warning struct {
	Code    WarningCode
	Message string
	Source  string // source name, if the warning concerns one
	Tag     string // node tag, if the warning concerns one
}
