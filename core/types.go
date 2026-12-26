package core

import "anysub/core/model"

// The public types. They are declared in core/model, which the subpackages can
// import.
//
// INV COR-11: package core only aliases the shared types and warning codes.
type (
	Request     = model.Request
	Input       = model.Input
	Resolver    = model.Resolver
	Result      = model.Result
	NodeInfo    = model.NodeInfo
	NodeList    = model.NodeList
	Templates   = model.Templates
	Scenario    = model.Scenario
	Step        = model.Step
	Override    = model.Override
	URLTestStep = model.URLTestStep
	DetourStep  = model.DetourStep
	Use         = model.Use
	Protocol    = model.Protocol
	Target      = model.Target
	Warning     = model.Warning
	WarningCode = model.WarningCode
)

// Kinds of resulting outbounds.
const (
	ProtocolVLESS       = model.ProtocolVLESS
	ProtocolShadowsocks = model.ProtocolShadowsocks
	ProtocolURLTest     = model.ProtocolURLTest
)

// Targets of a build.
const (
	TargetSingBox = model.TargetSingBox
	TargetXray    = model.TargetXray
	TargetLinks   = model.TargetLinks
)

// Codes of warnings.
const (
	WarningLinkSkipped            = model.WarningLinkSkipped
	WarningDuplicateNode          = model.WarningDuplicateNode
	WarningNodeUnsupported        = model.WarningNodeUnsupported
	WarningDNSFailed              = model.WarningDNSFailed
	WarningResolveDNSEmptyHost    = model.WarningResolveDNSEmptyHost
	WarningTLSInsecureUnsupported = model.WarningTLSInsecureUnsupported
	WarningStepSkipped            = model.WarningStepSkipped
	WarningUseNotFound            = model.WarningUseNotFound
	WarningUseIgnored             = model.WarningUseIgnored
	WarningSelectorPrefix         = model.WarningSelectorPrefix
	WarningNotValidated           = model.WarningNotValidated
	WarningSelectionLost          = model.WarningSelectionLost
	WarningScenarioNotApplied     = model.WarningScenarioNotApplied
	WarningSourceSkipped          = model.WarningSourceSkipped
	WarningRefMissing             = model.WarningRefMissing
	WarningGroupEmpty             = model.WarningGroupEmpty
	WarningSourceNotInBuild       = model.WarningSourceNotInBuild
)
