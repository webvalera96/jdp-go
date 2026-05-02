// Package ast defines a syntax tree for Jenkins Declarative Pipeline (Jenkinsfile)
// aligned with https://github.com/rtyler/jdp grammar — not full Groovy.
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

type DirAgent struct {
	Agent Agent `json:"agent"`
}

type DirStages struct {
	Stages []Stage `json:"stages"`
}

type DirEnvironment struct {
	Properties []EnvProperty `json:"properties"`
}

type DirOptions struct {
	Funcs []FuncCall `json:"funcs"`
}

type DirParameters struct {
	Steps []Step `json:"steps"`
}

type DirPost struct {
	Blocks []PostBlock `json:"blocks"`
}

type DirTools struct {
	Entries []ToolEntry `json:"entries"`
}

type DirTriggers struct {
	Funcs []FuncCall `json:"funcs"`
}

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

type AgentKind string

const (
	AgentAny       AgentKind = "any"
	AgentNone      AgentKind = "none"
	AgentBlockKind AgentKind = "block"
)

type AgentBlock struct {
	Kubernetes *KubernetesAgent `json:"kubernetes,omitempty"`
	Docker     *DockerAgent     `json:"docker,omitempty"`
	Dockerfile *DockerfileAgent `json:"dockerfile,omitempty"`
	Node       *NodeAgent       `json:"node,omitempty"`
	Label      string           `json:"label,omitempty"`
}

type KubernetesAgent struct {
	DefaultContainer string `json:"defaultContainer,omitempty"`
	YAML             string `json:"yaml,omitempty"`
	YAMLFile         string `json:"yamlFile,omitempty"`
}

type DockerAgent struct {
	Image                 string `json:"image,omitempty"`
	ReuseNode             *bool  `json:"reuseNode,omitempty"`
	Label                 string `json:"label,omitempty"`
	Args                  string `json:"args,omitempty"`
	RegistryURL           string `json:"registryUrl,omitempty"`
	RegistryCredentialsID string `json:"registryCredentialsId,omitempty"`
	CustomWorkspace       string `json:"customWorkspace,omitempty"`
}

type DockerfileAgent struct {
	ReuseNode           *bool  `json:"reuseNode,omitempty"`
	Filename            string `json:"filename,omitempty"`
	Dir                 string `json:"dir,omitempty"`
	Label               string `json:"label,omitempty"`
	AdditionalBuildArgs string `json:"additionalBuildArgs,omitempty"`
	Args                string `json:"args,omitempty"`
	CustomWorkspace     string `json:"customWorkspace,omitempty"`
}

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

type SBWhen struct {
	When *When `json:"when"`
}
type SBFailFast struct {
	Value bool `json:"failFast"`
}
type SBOptions struct {
	Options *OptionsBlock `json:"options"`
}
type SBAgent struct {
	Agent Agent `json:"agent"`
}
type SBEnvironment struct {
	Environment *EnvironmentBlk `json:"environment"`
}
type SBInput struct {
	Input *InputBlk `json:"input"`
}
type SBTools struct {
	Tools *ToolsBlk `json:"tools"`
}
type SBSteps struct {
	Steps *StepsBlk `json:"steps"`
}
type SBParallel struct {
	Parallel *ParallelBlk `json:"parallel"`
}
type SBNestedStages struct {
	Stages *NestedStages `json:"nestedStages"`
}
type SBPost struct {
	Post *PostBlk `json:"post"`
}

type OptionsBlock struct {
	Funcs []FuncCall `json:"funcs"`
}

type EnvironmentBlk struct {
	Properties []EnvProperty `json:"properties"`
}

type InputBlk struct {
	Message   string `json:"message,omitempty"`
	Submitter string `json:"submitter,omitempty"`
	ID        string `json:"id,omitempty"`
}

type ToolsBlk struct {
	Entries []ToolEntry `json:"entries"`
}

type StepsBlk struct {
	Steps []Step `json:"steps"`
}

type ParallelBlk struct {
	Stages []Stage `json:"stages"`
}

type NestedStages struct {
	Stages []Stage `json:"stages"`
}

type PostBlk struct {
	Blocks []PostBlock `json:"blocks"`
}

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

type ParenArgs struct {
	Kwargs []*KwArg  `json:"kwargs,omitempty"`
	Args   []*Arg    `json:"args,omitempty"`
	Func   *FuncCall `json:"func,omitempty"`
}

type KwArg struct {
	Name string `json:"name"`
	Arg  *Arg   `json:"arg"`
}

type Arg struct {
	Value *Value   `json:"value,omitempty"`
	Step  *Step    `json:"step,omitempty"`
	Map   []*KwArg `json:"map,omitempty"`
	Array []*Arg   `json:"array,omitempty"`
}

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

type SimpleStep struct {
	Name  string        `json:"name"`
	Paren *ParenArgs    `json:"paren,omitempty"`
	Args  *ParenArgs    `json:"args,omitempty"`  // Groovy-style args without parens
	Chain []*SimpleStep `json:"chain,omitempty"` // after `.`
}

type BlockStep struct {
	Name  string     `json:"name"`
	Paren *ParenArgs `json:"paren,omitempty"`
	Steps []Step     `json:"steps"`
}

// When is the `when { ... }` directive body.
type When struct {
	Items []WhenItem `json:"items"`
}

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

type WhenQualifier struct {
	BeforeInput   *bool `json:"beforeInput,omitempty"`
	BeforeAgent   *bool `json:"beforeAgent,omitempty"`
	BeforeOptions *bool `json:"beforeOptions,omitempty"`
}

type WhenNot struct {
	Conditions []WhenItem `json:"conditions"`
}

type WhenAllOf struct {
	Conditions []WhenItem `json:"conditions"`
}

type WhenAnyOf struct {
	Conditions []WhenItem `json:"conditions"`
}

type WhenBranch struct {
	Pattern string `json:"pattern"`
}

type WhenTag struct {
	Tag string `json:"tag"`
}

type WhenTriggered struct {
	By string `json:"by"`
}

type WhenEnvironment struct {
	Kwargs []*KwArg `json:"kwargs"`
}

// WhenExpression is opaque Groovy; pest uses first `}` (non–string-aware).
type WhenExpression struct {
	Body string `json:"body"`
}
