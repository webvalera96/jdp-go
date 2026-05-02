// Package ast is the syntax tree for Jenkins Declarative Pipeline, aligned with
// https://github.com/rtyler/jdp — not a full Groovy AST.
//
// Top-level structure is [Pipeline]: optional text before `pipeline {`,
// an ordered list of directives, then any trailing source after the closing `}`.
//
// JSON struct tags are stable for serialization; several fields intentionally
// hold raw Groovy fragments (for example [Step.Script], [WhenExpression.Body])
// where the parser does not interpret the inner language.
package ast

// Pipeline is the root after the leading `pipeline {` ... `}` block.
type Pipeline struct {
	Preceding  string      `json:"preceding,omitempty"`
	Directives []Directive `json:"directives"`
	Trailing   string      `json:"trailing,omitempty"`
}

// Directive is a top-level item inside `pipeline { }`.
type Directive interface {
	directive()
}

func (*DirAgent) directive()       {}
func (*DirStages) directive()      {}
func (*DirEnvironment) directive() {}
func (*DirOptions) directive()     {}
func (*DirParameters) directive()  {}
func (*DirPost) directive()        {}
func (*DirTools) directive()       {}
func (*DirTriggers) directive()    {}

// DirAgent is the top-level `agent` directive.
type DirAgent struct {
	Agent Agent `json:"agent"`
}

// DirStages is the top-level `stages { ... }` block.
type DirStages struct {
	Stages []Stage `json:"stages"`
}

// DirEnvironment is the top-level `environment { ... }` block.
type DirEnvironment struct {
	Properties []EnvProperty `json:"properties"`
}

// DirOptions is the top-level `options { ... }` block.
type DirOptions struct {
	Funcs []FuncCall `json:"funcs"`
}

// DirParameters is the top-level `parameters { ... }` block.
type DirParameters struct {
	Steps []Step `json:"steps"`
}

// DirPost is the top-level `post { ... }` block.
type DirPost struct {
	Blocks []PostBlock `json:"blocks"`
}

// DirTools is the top-level `tools { ... }` block.
type DirTools struct {
	Entries []ToolEntry `json:"entries"`
}

// DirTriggers is the top-level `triggers { ... }` block.
type DirTriggers struct {
	Funcs []FuncCall `json:"funcs"`
}

// ToolEntry is one `name version` pair inside `tools`.
type ToolEntry struct {
	Name string `json:"name"`
	Ver  string `json:"version"`
}

// EnvProperty is either IDENT = string or credentials(...) form.
type EnvProperty struct {
	Key          string `json:"key,omitempty"`
	Value        string `json:"value,omitempty"`
	CredentialID string `json:"credentialId,omitempty"` // credentials('id')
}

// Agent is `agent any | none | { ... }`.
type Agent struct {
	Kind  AgentKind   `json:"kind"`
	Block *AgentBlock `json:"block,omitempty"`
}

// AgentKind distinguishes `agent any`, `agent none`, and a braced agent block.
type AgentKind string

const (
	AgentAny       AgentKind = "any"
	AgentNone      AgentKind = "none"
	AgentBlockKind AgentKind = "block"
)

// AgentBlock holds one of the structured agent forms inside `agent { ... }`.
type AgentBlock struct {
	Kubernetes *KubernetesAgent `json:"kubernetes,omitempty"`
	Docker     *DockerAgent     `json:"docker,omitempty"`
	Dockerfile *DockerfileAgent `json:"dockerfile,omitempty"`
	Node       *NodeAgent       `json:"node,omitempty"`
	Label      string           `json:"label,omitempty"`
}

// KubernetesAgent is the `kubernetes { ... }` agent form.
type KubernetesAgent struct {
	DefaultContainer string `json:"defaultContainer,omitempty"`
	YAML             string `json:"yaml,omitempty"`
	YAMLFile         string `json:"yamlFile,omitempty"`
}

// DockerAgent is the `docker { ... }` agent form.
type DockerAgent struct {
	Image                 string `json:"image,omitempty"`
	ReuseNode             *bool  `json:"reuseNode,omitempty"`
	Label                 string `json:"label,omitempty"`
	Args                  string `json:"args,omitempty"`
	RegistryURL           string `json:"registryUrl,omitempty"`
	RegistryCredentialsID string `json:"registryCredentialsId,omitempty"`
	CustomWorkspace       string `json:"customWorkspace,omitempty"`
}

// DockerfileAgent is the `dockerfile { ... }` agent form.
type DockerfileAgent struct {
	ReuseNode           *bool  `json:"reuseNode,omitempty"`
	Filename            string `json:"filename,omitempty"`
	Dir                 string `json:"dir,omitempty"`
	Label               string `json:"label,omitempty"`
	AdditionalBuildArgs string `json:"additionalBuildArgs,omitempty"`
	Args                string `json:"args,omitempty"`
	CustomWorkspace     string `json:"customWorkspace,omitempty"`
}

// NodeAgent is the `node { ... }` agent form.
type NodeAgent struct {
	Label           string `json:"label,omitempty"`
	CustomWorkspace string `json:"customWorkspace,omitempty"`
}

// Stage is `stage('name') { ... }`.
type Stage struct {
	Name string          `json:"name"`
	Body []StageBodyItem `json:"body"`
}

// StageBodyItem preserves declaration order inside a stage.
type StageBodyItem interface {
	stageBodyItem()
}

func (*SBWhen) stageBodyItem()         {}
func (*SBFailFast) stageBodyItem()     {}
func (*SBOptions) stageBodyItem()      {}
func (*SBAgent) stageBodyItem()        {}
func (*SBEnvironment) stageBodyItem()  {}
func (*SBInput) stageBodyItem()        {}
func (*SBTools) stageBodyItem()        {}
func (*SBSteps) stageBodyItem()        {}
func (*SBParallel) stageBodyItem()     {}
func (*SBNestedStages) stageBodyItem() {}
func (*SBPost) stageBodyItem()         {}

// SBWhen is a stage-level `when { ... }` block.
type SBWhen struct {
	When *When `json:"when"`
}

// SBFailFast is `failFast` inside a stage (parallel parent semantics).
type SBFailFast struct {
	Value bool `json:"failFast"`
}

// SBOptions is stage-level `options { ... }`.
type SBOptions struct {
	Options *OptionsBlock `json:"options"`
}

// SBAgent is stage-level `agent ...`.
type SBAgent struct {
	Agent Agent `json:"agent"`
}

// SBEnvironment is stage-level `environment { ... }`.
type SBEnvironment struct {
	Environment *EnvironmentBlk `json:"environment"`
}

// SBInput is stage-level `input { ... }`.
type SBInput struct {
	Input *InputBlk `json:"input"`
}

// SBTools is stage-level `tools { ... }`.
type SBTools struct {
	Tools *ToolsBlk `json:"tools"`
}

// SBSteps is stage-level `steps { ... }`.
type SBSteps struct {
	Steps *StepsBlk `json:"steps"`
}

// SBParallel is stage-level `parallel { ... }`.
type SBParallel struct {
	Parallel *ParallelBlk `json:"parallel"`
}

// SBNestedStages is stage-level nested `stages { ... }`.
type SBNestedStages struct {
	Stages *NestedStages `json:"nestedStages"`
}

// SBPost is stage-level `post { ... }`.
type SBPost struct {
	Post *PostBlk `json:"post"`
}

// OptionsBlock is the inner `options` body as a list of function calls.
type OptionsBlock struct {
	Funcs []FuncCall `json:"funcs"`
}

// EnvironmentBlk is the inner `environment` body.
type EnvironmentBlk struct {
	Properties []EnvProperty `json:"properties"`
}

// InputBlk captures common `input` sub-fields.
type InputBlk struct {
	Message   string `json:"message,omitempty"`
	Submitter string `json:"submitter,omitempty"`
	ID        string `json:"id,omitempty"`
}

// ToolsBlk is the inner `tools` body.
type ToolsBlk struct {
	Entries []ToolEntry `json:"entries"`
}

// StepsBlk is the inner `steps` body.
type StepsBlk struct {
	Steps []Step `json:"steps"`
}

// ParallelBlk holds parallel child stages.
type ParallelBlk struct {
	Stages []Stage `json:"stages"`
}

// NestedStages holds nested child stages.
type NestedStages struct {
	Stages []Stage `json:"stages"`
}

// PostBlk is the inner `post` body (condition blocks).
type PostBlk struct {
	Blocks []PostBlock `json:"blocks"`
}

// PostBlock is one `condition { steps ... }` under post.
type PostBlock struct {
	Condition string `json:"condition"` // always, failure, ...
	Steps     []Step `json:"steps"`
}

// FuncCall matches jdp `func` rule (IDENT with optional parens and nested func tail).
type FuncCall struct {
	Name  string     `json:"name"`
	Paren *ParenArgs `json:"paren,omitempty"`
	Tail  *FuncCall  `json:"tail,omitempty"` // e.g. buildDiscarder logRotator(...)
}

// ParenArgs is a parenthesized argument list, optional trailing closure call, etc.
type ParenArgs struct {
	Kwargs []*KwArg  `json:"kwargs,omitempty"`
	Args   []*Arg    `json:"args,omitempty"`
	Func   *FuncCall `json:"func,omitempty"`
}

// KwArg is a named argument `name: value` in a Groovy-like call list.
type KwArg struct {
	Name string `json:"name"`
	Arg  *Arg   `json:"arg"`
}

// Arg is one positional or structured argument (map, array, nested step).
type Arg struct {
	Value *Value   `json:"value,omitempty"`
	Step  *Step    `json:"step,omitempty"`
	Map   []*KwArg `json:"map,omitempty"`
	Array []*Arg   `json:"array,omitempty"`
}

// Value is a literal or magic string (env concatenation, etc.).
type Value struct {
	String string `json:"string,omitempty"`
	Bool   *bool  `json:"bool,omitempty"`
	Number string `json:"number,omitempty"`
	Magic  string `json:"magic,omitempty"` // raw env./scm./.../WORKSPACE + concat
}

// Step is a declarative step, script step, checkout scm, or block step.
type Step struct {
	CheckoutSCM bool        `json:"checkoutScm,omitempty"`
	Script      string      `json:"script,omitempty"` // opaque groovy body
	Simple      *SimpleStep `json:"simple,omitempty"`
	Block       *BlockStep  `json:"block,omitempty"`
}

// SimpleStep is a single step invocation, optionally chained with `.`.
type SimpleStep struct {
	Name  string        `json:"name"`
	Paren *ParenArgs    `json:"paren,omitempty"`
	Args  *ParenArgs    `json:"args,omitempty"`  // Groovy-style args without parens
	Chain []*SimpleStep `json:"chain,omitempty"` // after `.`
}

// BlockStep is a block-shaped step (e.g. `timeout { ... }`) with inner steps.
type BlockStep struct {
	Name  string     `json:"name"`
	Paren *ParenArgs `json:"paren,omitempty"`
	Steps []Step     `json:"steps"`
}

// When is the `when { ... }` directive body.
type When struct {
	Items []WhenItem `json:"items"`
}

// WhenItem is one clause inside `when { ... }`.
type WhenItem interface {
	whenItem()
}

func (*WhenQualifier) whenItem()   {}
func (*WhenNot) whenItem()         {}
func (*WhenAllOf) whenItem()       {}
func (*WhenAnyOf) whenItem()       {}
func (*WhenBranch) whenItem()      {}
func (*WhenTag) whenItem()         {}
func (*WhenTriggered) whenItem()   {}
func (*WhenEnvironment) whenItem() {}
func (*WhenExpression) whenItem()  {}

// WhenQualifier captures `beforeAgent`, `beforeInput`, or `beforeOptions` flags.
type WhenQualifier struct {
	BeforeInput   *bool `json:"beforeInput,omitempty"`
	BeforeAgent   *bool `json:"beforeAgent,omitempty"`
	BeforeOptions *bool `json:"beforeOptions,omitempty"`
}

// WhenNot is `not { ... }`.
type WhenNot struct {
	Conditions []WhenItem `json:"conditions"`
}

// WhenAllOf is `allOf { ... }`.
type WhenAllOf struct {
	Conditions []WhenItem `json:"conditions"`
}

// WhenAnyOf is `anyOf { ... }`.
type WhenAnyOf struct {
	Conditions []WhenItem `json:"conditions"`
}

// WhenBranch is `branch 'pattern'`.
type WhenBranch struct {
	Pattern string `json:"pattern"`
}

// WhenTag is `tag '...'` inside when.
type WhenTag struct {
	Tag string `json:"tag"`
}

// WhenTriggered is `triggeredBy '...'`.
type WhenTriggered struct {
	By string `json:"by"`
}

// WhenEnvironment is `environment name: 'value', ...`.
type WhenEnvironment struct {
	Kwargs []*KwArg `json:"kwargs"`
}

// WhenExpression is opaque Groovy; pest uses first `}` (non–string-aware).
type WhenExpression struct {
	Body string `json:"body"`
}
