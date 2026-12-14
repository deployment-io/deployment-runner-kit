package parameters_enums

import "fmt"

/*
RepoCloneUrl
RepoName
*/

type Key uint

const (
	RepoCloneUrl               Key = 1
	RepoName                   Key = 2
	RepoBranch                 Key = 3
	RepoProviderToken          Key = 4
	RepoDirectoryPath          Key = 5
	RepoGitProvider            Key = 6
	LoggerType                 Key = 7
	OrganizationIDNamespace    Key = 8
	DeploymentID               Key = 9
	BuildID                    Key = 10
	EnvironmentID              Key = 11
	RootDirectory              Key = 12
	BuildCommand               Key = 13
	PublishDirectory           Key = 14
	NodeVersion                Key = 15
	EnvironmentVariables       Key = 16 //map[string][string]
	EnvironmentFiles           Key = 17 //map[string][string]
	Region                     Key = 18
	CloudfrontID               Key = 19
	CommitHash                 Key = 20
	Cpu                        Key = 21
	Memory                     Key = 22
	Runtime                    Key = 23
	DockerImageNameAndTag      Key = 24
	DockerBuildArgs            Key = 25
	VpcID                      Key = 26
	InternetGatewayID          Key = 27
	Subnets                    Key = 28 //map[string]string
	ElasticIPAllocations       Key = 29 //map[string]string
	NatGateways                Key = 30 //map[string]string
	RouteTables                Key = 31 //map[string]string
	EcsClusterArn              Key = 32
	VpcCidr                    Key = 33
	Port                       Key = 34
	HealthCheckPath            Key = 35
	PublicSubnets              Key = 36 //[]string/primitive.A
	EcrRepositoryUri           Key = 37
	DockerRepositoryUriWithTag Key = 38
	EcsTaskExecutionRoleArn    Key = 39
	PrivateSubnets             Key = 40 //[]string/primitive.A
	AlbSecurityGroupId         Key = 41
	LoadBalancerArn            Key = 42
	TargetGroupArn             Key = 43
	EcsServiceArn              Key = 44
	TaskDefinitionArn          Key = 45
	InstallationId             Key = 46

	//CpuArchitecture         Key = 47

	ResponseHeaders            Key = 48
	Domains                    Key = 49
	RedirectDomain             Key = 50
	AcmCertificateArn          Key = 51
	CertificateRegion          Key = 52
	CertificateDomain          Key = 53
	CertificateID              Key = 54
	ParentDomain               Key = 55
	CreateMultipleNats         Key = 56
	ErrorPages                 Key = 57
	PreviewID                  Key = 58
	IsPreview                  Key = 59
	EcsClusterName             Key = 60
	ShouldSendChatOutput       Key = 61
	JobID                      Key = 62
	SecretName                 Key = 63
	SecretValue                Key = 64
	IsPrivateRegistry          Key = 65
	DeployedFromImage          Key = 66
	IsPrivateService           Key = 67
	DeploymentName             Key = 68
	EnvironmentName            Key = 69
	RdsEngine                  Key = 70
	CpuMemoryRDSInstance       Key = 71
	AllocatedStorage           Key = 72
	MaxAllocatedStorage        Key = 73
	UseMultiAz                 Key = 74
	UseDeletionProtection      Key = 75
	ApplyRdsChangesImmediately Key = 76
	ShouldUpdatePassword       Key = 77
	DockerFilePath             Key = 78
	StartCommand               Key = 79
	NixPacksUsernameKey        Key = 80
	NixPacksPasswordKey        Key = 81
	OrganizationIdFromJob      Key = 82
	// 83–95 belonged to the removed automations feature; stored job documents may
	// still contain them — never reuse these numbers.
	IsSpa                  Key = 96
	StartTime              Key = 97
	EndTime                Key = 98
	SearchPattern          Key = 99
	JobOutput              Key = 100 //string - JSON-encoded structured output from job commands
	DebugGetDeploymentLogs Key = 101
	TaskID                 Key = 102
	StepIndex              Key = 103 //int64 - 0-based index into Task.Steps
	TaskBranchName         Key = 104 //string - shared Task branch name across all repos
	Repositories           Key = 105 //string - JSON-encoded []tasks.RepositoryEntry
	TaskTitle              Key = 106 //string - Task.Title; surfaced in commit message trailer
	DashboardURL           Key = 107 //string - dashboard base URL (e.g., https://app.deployment.io); used to construct Task-URL trailer
	AgentEnvVars           Key = 108 //map[string]string - decrypted env vars for agent spawn (e.g., {ANTHROPIC_API_KEY: ...}). Injected by deployment-server at Job pickup; never persisted back to MongoDB.
	StepPrompt             Key = 109 //string - the Step's prompt passed to agentbox via STEP_PROMPT env var
	PreviousStepsSummary   Key = 110 //string - summary of prior Steps' agent outputs; passed via PREVIOUS_STEPS_SUMMARY. Empty for default zero-Step Tasks and for Step 0 of multi-Step Tasks.
	Model                  Key = 111 //string - resolved model identifier (e.g., "sonnet", "opus", or pinned version)
	MaxTurns               Key = 112 //int64 - hard cap on agent turns within this dispatch (default 30)
	TokenBudget            Key = 113 //int64 - hard cap on total tokens consumed within this dispatch (0 = uncapped)
	AgentboxImage          Key = 114 //string - the agentbox Docker image reference (e.g., "deploymenthq/agentbox:1.0.0")
	AgentType              Key = 115 //string - agentbox AGENT_TYPE selector ("claude-code" in v1)
	AdditionalAllowedHosts Key = 116 //string - comma-separated extra hostnames the agentbox proxy will allow; the RESOLVED org-level + per-Task union, stamped by deployment-server at pickup (per-Task half arrives as TaskAdditionalAllowedHosts below)
	ClaudeCodeVersion      Key = 117 //string - pinned @anthropic-ai/claude-code version installed inside agentbox (e.g., "2.1.141"); empty = use the agentbox image's Dockerfile-baked default
	CodexVersion           Key = 118 //string - pinned @openai/codex version installed inside agentbox (e.g., "0.136.0"); empty = use the agentbox image's Dockerfile-baked default
	SessionUUID            Key = 119 //string - stable Assistant-session UUID forwarded to agentbox as SESSION_ID (the agent's --session-id) for conversation continuity / crash recovery across re-runs
	AgentProvider          Key = 120 //string - llm_provider_enums.Provider slug ("anthropic-direct", "aws-bedrock", "anthropic-subscription", ...) telling the runner HOW to authenticate. Typed sibling of AgentType, deliberately NOT a marker inside AgentEnvVars: this is a control decision the runner acts on, not payload for the container.
	// TaskAdditionalAllowedHosts carries the Task's OWN half of the allowlist,
	// stamped at Job creation from Task.AdditionalAllowedHosts like every other
	// Task-derived execution input (Model, MaxTurns, AgentType, AgentboxImage,
	// ...). Deliberately a SEPARATE key from AdditionalAllowedHosts above, which
	// carries the org+Task union deployment-server computes at pickup and the
	// runner reads. Writing the Task's list into that key would make it
	// unrecoverable once the union overwrote it, and a host removed from org
	// settings could then never be dropped from a pending Job — breaking the
	// property that org edits take effect at the next pickup. Two lists, two
	// keys: this one is the immutable input, that one the resolved output.
	TaskAdditionalAllowedHosts Key = 121 //string - comma-separated hostnames from Task.AdditionalAllowedHosts; unioned with the org list into AdditionalAllowedHosts at pickup, never read by the runner directly
	// ReviewParticipation is the RESOLVED review participation for this Step
	// Job — the Task's ReviewMode already clamped against the org's policy at
	// Job creation (kit's agent_policy_models.ClampParticipation). Never zero
	// at the runner: zero means "inherit" on the Task, and inheritance is
	// resolved control-plane side so the runner never looks up a policy.
	ReviewParticipation Key = 122 //int64 - resolved review_enums.Participation (1 On, 2 Advisory, 3 Off)
	// ReviewMustFixThresholds carries the org's must-fix policy already
	// resolved per parameter, so the runner can decide MustFixOpen without
	// importing kit. One entry per parameter that has a NON-ZERO resolved
	// threshold; an absent parameter is annotate-only, which is why absence
	// and a zero value mean the same thing and neither is ever met.
	ReviewMustFixThresholds Key = 123 //string - JSON object of decimal parameter value -> decimal severity value, e.g. {"1":4,"2":4}
	// ReviewSpec is what the change is reviewed AGAINST: the Task's TaskSpec
	// snapshot as JSON, or the Task description when the Task carries no spec
	// (every directly-created Task).
	ReviewSpec Key = 124 //string - JSON of task_models.TaskSpec, or the Task description when Spec is nil

	// ReviewAgentType / ReviewModel are the Task's own REVIEWER, stamped AT
	// JOB CREATION (kit's run_task_step setReviewParameters) from
	// Task.ReviewModel, with the agent derived from the model by
	// task_models.AgentTypeForModel. There is no reviewer agent-type input
	// anywhere: a reviewer IS a model, and the agent follows from it.
	//
	// BOTH ARE ABSENT when the Task carries no ReviewModel, and absence is
	// the whole backward-compatibility story. A Job with neither key runs its
	// review on the Job's own AgentType / Model / AgentEnvVars /
	// AgentProvider, exactly as every Job did before the reviewer existed —
	// so an old runner that ignores 125-128 and a new runner that finds them
	// missing behave identically.
	ReviewAgentType Key = 125 //string - agentbox AGENT_TYPE for REVIEW rounds only, derived from ReviewModel. Absent = the review runs on the Job's own AgentType.
	ReviewModel     Key = 126 //string - the reviewer's model identifier. Absent = the review runs on the Job's own Model.
	// ReviewAgentEnvVars / ReviewAgentProvider are the reviewer's half of the
	// credential pair, stamped AT PICKUP by deployment-server
	// (injectTaskAgentEnvVars) beside the implementer's 108/120 and resolved
	// from the SAME org read — only when ReviewAgentType is present.
	//
	// ReviewAgentEnvVars is NEVER PERSISTED. Like AgentEnvVars 108 it carries
	// decrypted secrets that live in the in-memory job.Parameters for one
	// pickup response and travel to the runner over RPC; nothing writes them
	// back to the Job document.
	//
	// ReviewAgentProvider is the presence test the runner keys on: 125 present
	// with 128 absent means the reviewer's credentials could not be resolved,
	// and the round fails naming the reviewer rather than quietly running on
	// the implementer's. An EMPTY or absent 127 with 128 present is
	// legitimate — for Bedrock or a strict subscription org the bundle holds
	// no secrets at all, exactly as 108 already can be empty.
	ReviewAgentEnvVars  Key = 127 //map[string]string - decrypted env vars for the REVIEW round's agent spawn. Injected at pickup; never persisted back to MongoDB.
	ReviewAgentProvider Key = 128 //string - llm_provider_enums.Provider slug for the reviewer. Typed sibling of ReviewAgentType, stamped at pickup from the same org read as 127.
	// ReviewFixThresholds is the FIX half of the review policy, stamped AT
	// JOB CREATION beside ReviewMustFixThresholds 123 and resolved per
	// parameter the same way: a finding at or above its parameter's fix
	// threshold is sent back to the implementer for a fix round, while 123
	// stays the HOLD threshold that decides MustFixOpen. One entry per
	// parameter with a non-zero resolved fix severity. ABSENT (a Job created
	// by an older control plane) means the fix threshold equals the hold
	// threshold — exactly today's behaviour.
	ReviewFixThresholds Key = 129 //string - JSON object of decimal parameter value -> decimal severity value, e.g. {"1":2,"2":2}
	// RestartOnly is set on Restart Jobs. The deploy command deploys the given
	// image and records nothing on the build or the deployment except the
	// build's TaskDefinitionArn.
	RestartOnly Key = 130 //bool
	// ReviewShadowEffort is a TEMPORARY measurement knob: the reasoning effort
	// for one extra, log-only review the runner runs right after review round
	// 1 (see the runner's run_review_stage_shadow.go). Stamped at Job creation
	// only for the organizations the control plane is configured to measure;
	// absent means no shadow review. Remove it when per-Task review depth
	// replaces the measurement.
	ReviewShadowEffort Key = 131 //string - one of low, medium, high, xhigh, max
	// RefreshInfraContext asks the runner to rescan its own infrastructure
	// (its AWS account and region) and save the result before materializing
	// the context. Stamped at Job creation when the stored scan is older than
	// the control plane's maximum context age; absent means no rescan.
	RefreshInfraContext Key = 132 //bool
	// RefreshRepoCatalog asks the runner to have deployment-server rebuild the
	// org's repo catalog while materializing the context. Stamped at Job
	// creation when the stored catalog is older than the maximum context age;
	// absent means the stored catalog is used.
	RefreshRepoCatalog Key = 133 //bool
	// ReviewLevel is the Task's review level: "thorough" asks the runner to
	// run the review loop's rounds at a higher reasoning effort where the
	// reviewer supports it. Stamped only for Thorough; absent means standard
	// (the reviewer model's default effort).
	ReviewLevel Key = 134 //string - one of standard, thorough
	// QAModel / QAAgentType are the QA run's model and agent, stamped AT JOB
	// CREATION (kit's run_task_step setQAParameters) from Task.QAModel, else
	// Task.ReviewModel, with the agent derived from the model by
	// AgentTypeForModel. BOTH ARE ABSENT when the Task has neither, and
	// absence means the QA run uses the Job's own Model and AgentType.
	QAModel     Key = 135 //string - the QA run's model identifier. Absent = the QA run uses the Job's own Model.
	QAAgentType Key = 136 //string - agentbox AGENT_TYPE for the QA run only, derived from QAModel. Absent = the QA run uses the Job's own AgentType.
	// QAAgentEnvVars / QAAgentProvider are the QA run's half of the agent
	// credentials, injected by deployment-server AT PICKUP from the same org
	// read as the implementer's and the reviewer's — only when QAAgentType is
	// present. QAAgentEnvVars is NEVER PERSISTED, like AgentEnvVars 108.
	QAAgentEnvVars  Key = 137 //map[string]string - decrypted env vars for the QA run's agent spawn. Injected at pickup; never persisted back to MongoDB.
	QAAgentProvider Key = 138 //string - llm_provider_enums.Provider slug for the QA run. Typed sibling of QAAgentType, stamped at pickup from the same org read as 137.
	// VerifyBrowserImage is the verify-browser image verify_preview_rendered
	// runs its checks in. Stamped AT JOB CREATION and pinned across a Task's
	// Steps, like AgentboxImage 114. Absent = the runner's own default.
	VerifyBrowserImage Key = 139 //string - the verify-browser Docker image reference (e.g., "docker.io/deploymenthq/verify-browser:1.0.0")
	// ProductionQATargets is what a production QA Job checks, stamped AT JOB
	// CREATION by app-server: one entry per deployed repository, the URL the
	// QA run opens and the custom domains it may be redirected to.
	ProductionQATargets Key = 140 //string - JSON array of {"repository": "<index>-<owner/name>", "url": "<https url>", "hosts": ["<custom domain>", ...]}
	// PreDeployCommand is a web or private service's pre-deploy command (e.g.
	// database migrations). The runner runs it once, as a one-off task from the
	// newly registered task definition, before the service is created or
	// updated; a failure fails the deploy. Stamped AT JOB CREATION only when
	// new code deploys (a build of a commit) — never on Restart or Rollback.
	// Absent means no pre-deploy command.
	PreDeployCommand Key = 141 //string
	// TaskSecurityGroupIds are the security groups a Task's backend preview runs
	// in (the service and its pre-deploy one-off task). When set, the ECS network
	// configuration uses exactly these groups instead of the VPC's default one,
	// and an existing service is moved onto them. Set only by the runner for a
	// Task's preview stack — never for production deploys.
	TaskSecurityGroupIds Key = 142 //primitive.A of strings - security group ids
	BuildSecrets         Key = 143 //map[string]string - decrypted build secrets (name → value) for the Job's docker build. Injected by deployment-server at Job pickup; never persisted back to MongoDB.
	// CloudMapNamespaceNames are the Cloud Map namespace names an environment's
	// deployments recorded (deleted deployments included), stamped AT JOB
	// CREATION of a Delete environment Cloud Map namespaces Job.
	CloudMapNamespaceNames Key = 144 //primitive.A of strings - namespace names
	// ProductionWatchTargets are the deployed repositories a production watch
	// Job watches, stamped AT JOB CREATION.
	ProductionWatchTargets Key = 145 //string - JSON array of tasks.ProductionWatchTargetV1
	// ProductionEvidence is which services and time windows of the deploy a
	// fix Task fixes the runner reads production logs from, stamped AT JOB
	// CREATION of a fix Task's Step Job.
	ProductionEvidence Key = 146 //string - JSON of tasks.ProductionEvidenceV1
	// DependencyBumpRequest is which repository of the Task a dependency bump
	// Job bumps, and to which merged libraries, stamped AT JOB CREATION.
	DependencyBumpRequest Key = 147 //string - JSON of tasks.DependencyBumpRequestV1
	// StartUpBumpSources are the merged repositories of the upstream Tasks a
	// Task's Step Job waits for, and what they provide, stamped AT JOB
	// CREATION of a Step Job: the runner bumps the Task's repositories to
	// them before the agent runs.
	StartUpBumpSources Key = 148 //string - JSON array of tasks.StartUpBumpSourceV1
	// RebuildTaskPreviewBranches are each Task repository's own Task branch for
	// a Rebuild preview Job, stamped AT JOB CREATION; the Job does not stamp
	// TaskBranchName.
	RebuildTaskPreviewBranches Key = 149 //string - JSON array of tasks.RebuildTaskPreviewBranchV1
	// PreviewCertificateDomain is the domain of the organization's preview
	// certificate for an Ensure preview certificate Job.
	PreviewCertificateDomain Key = 150 //string - the certificate's domain, *.<slug>.deploymentpreview.com
)

var keyToString = map[Key]string{
	RepoCloneUrl:               "repo clone url",
	RepoName:                   "repo name",
	RepoBranch:                 "repo branch",
	RepoProviderToken:          "repo provider token",
	RepoDirectoryPath:          "repo directory path",
	RepoGitProvider:            "repo git provider",
	LoggerType:                 "logger type",
	OrganizationIDNamespace:    "organization id namespace",
	DeploymentID:               "deployment id",
	BuildID:                    "build id",
	EnvironmentID:              "environment id",
	RootDirectory:              "root directory",
	BuildCommand:               "build command",
	PublishDirectory:           "publish directory",
	NodeVersion:                "node version",
	EnvironmentVariables:       "environment variables",
	EnvironmentFiles:           "environment files",
	Region:                     "region",
	CloudfrontID:               "cloudfront",
	CommitHash:                 "commit hash",
	Cpu:                        "cpu",
	Memory:                     "memory",
	Runtime:                    "runtime",
	DockerImageNameAndTag:      "docker image name and tag",
	DockerBuildArgs:            "docker build arguments",
	VpcID:                      "vpc id",
	InternetGatewayID:          "internet gateway id",
	Subnets:                    "subnets map",
	ElasticIPAllocations:       "elastic ip allocations map",
	NatGateways:                "nat gateways map",
	RouteTables:                "route tables",
	EcsClusterArn:              "ecs cluster arn",
	VpcCidr:                    "vpc cidr",
	Port:                       "port",
	HealthCheckPath:            "health check path",
	PublicSubnets:              "public subnets",
	EcrRepositoryUri:           "ecr repository uri",
	DockerRepositoryUriWithTag: "docker repository with tag",
	EcsTaskExecutionRoleArn:    "ecs task execution role arn",
	PrivateSubnets:             "private subnets",
	AlbSecurityGroupId:         "alb security group id",
	LoadBalancerArn:            "load balancer arn",
	TargetGroupArn:             "target group arn",
	EcsServiceArn:              "ecs service arn",
	TaskDefinitionArn:          "task definition arn",
	InstallationId:             "installation id",
	//CpuArchitecture:         "cpu architecture",
	ResponseHeaders:            "response headers",
	Domains:                    "domains",
	RedirectDomain:             "redirect domain",
	AcmCertificateArn:          "ACM certificate Arn",
	CertificateRegion:          "Certificate region",
	CertificateDomain:          "Certificate domain",
	CertificateID:              "Certificate ID",
	ParentDomain:               "Parent domain",
	CreateMultipleNats:         "Create multiple nats",
	ErrorPages:                 "error pages",
	PreviewID:                  "Preview ID",
	IsPreview:                  "Is the job of type preview",
	EcsClusterName:             "ECS cluster name",
	ShouldSendChatOutput:       "Should output be sent back to the chat",
	JobID:                      "job Id",
	SecretName:                 "secret name",
	SecretValue:                "secret value",
	IsPrivateRegistry:          "is private registry",
	DeployedFromImage:          "deployed from image",
	IsPrivateService:           "is private service",
	DeploymentName:             "deployment name",
	EnvironmentName:            "environment name",
	RdsEngine:                  "rds engine",
	CpuMemoryRDSInstance:       "cpu memory rds instance",
	AllocatedStorage:           "allocated storage",
	MaxAllocatedStorage:        "max allocated storage",
	UseMultiAz:                 "use multi az",
	UseDeletionProtection:      "use deletion protection",
	ApplyRdsChangesImmediately: "apply rds changes immediately",
	ShouldUpdatePassword:       "should update password",
	DockerFilePath:             "docker file path",
	StartCommand:               "start command",
	NixPacksUsernameKey:        "nix packs username",
	NixPacksPasswordKey:        "nix packs password",
	OrganizationIdFromJob:      "org id from job",
	// 83–95 belonged to the removed automations feature; stored job documents may
	// still contain them — never reuse these numbers.
	IsSpa:                      "is spa",
	StartTime:                  "start time",
	EndTime:                    "end time",
	SearchPattern:              "search pattern",
	JobOutput:                  "job output",
	DebugGetDeploymentLogs:     "debug get deployment logs",
	TaskID:                     "task id",
	StepIndex:                  "step index",
	TaskBranchName:             "task branch name",
	Repositories:               "repositories",
	TaskTitle:                  "task title",
	DashboardURL:               "dashboard url",
	AgentEnvVars:               "agent env vars",
	StepPrompt:                 "step prompt",
	PreviousStepsSummary:       "previous steps summary",
	Model:                      "model",
	MaxTurns:                   "max turns",
	TokenBudget:                "token budget",
	AgentboxImage:              "agentbox image",
	AgentType:                  "agent type",
	AdditionalAllowedHosts:     "additional allowed hosts",
	ClaudeCodeVersion:          "claude code version",
	CodexVersion:               "codex version",
	SessionUUID:                "session uuid",
	AgentProvider:              "agent provider",
	TaskAdditionalAllowedHosts: "task additional allowed hosts",
	ReviewParticipation:        "review participation",
	ReviewMustFixThresholds:    "review must fix thresholds",
	ReviewSpec:                 "review spec",
	ReviewAgentType:            "review agent type",
	ReviewModel:                "review model",
	ReviewAgentEnvVars:         "review agent env vars",
	ReviewAgentProvider:        "review agent provider",
	ReviewFixThresholds:        "review fix thresholds",
	RestartOnly:                "restart only",
	ReviewShadowEffort:         "review shadow effort",
	RefreshInfraContext:        "refresh infra context",
	RefreshRepoCatalog:         "refresh repo catalog",
	ReviewLevel:                "review level",
	QAModel:                    "qa model",
	QAAgentType:                "qa agent type",
	QAAgentEnvVars:             "qa agent env vars",
	QAAgentProvider:            "qa agent provider",
	VerifyBrowserImage:         "verify browser image",
	ProductionQATargets:        "production qa targets",
	PreDeployCommand:           "pre deploy command",
	TaskSecurityGroupIds:       "task security group ids",
	BuildSecrets:               "build secrets",
	CloudMapNamespaceNames:     "cloud map namespace names",
	ProductionWatchTargets:     "production watch targets",
	ProductionEvidence:         "production evidence",
	DependencyBumpRequest:      "dependency bump request",
	StartUpBumpSources:         "start up bump sources",
	RebuildTaskPreviewBranches: "rebuild task preview branches",
	PreviewCertificateDomain:   "Preview certificate domain",
}

func (k Key) String() string {
	s, ok := keyToString[k]
	if !ok {
		return ""
	}
	return s
}

var keyMap = map[Key]string{
	RepoCloneUrl:               "1",
	RepoName:                   "2",
	RepoBranch:                 "3",
	RepoProviderToken:          "4",
	RepoDirectoryPath:          "5",
	RepoGitProvider:            "6",
	LoggerType:                 "7",
	OrganizationIDNamespace:    "8",
	DeploymentID:               "9",
	BuildID:                    "10",
	EnvironmentID:              "11",
	RootDirectory:              "12",
	BuildCommand:               "13",
	PublishDirectory:           "14",
	NodeVersion:                "15",
	EnvironmentVariables:       "16", //map[string][string]
	EnvironmentFiles:           "17", //map[string][string]
	Region:                     "18",
	CloudfrontID:               "19",
	CommitHash:                 "20",
	Cpu:                        "21",
	Memory:                     "22",
	Runtime:                    "23",
	DockerImageNameAndTag:      "24",
	DockerBuildArgs:            "25",
	VpcID:                      "26",
	InternetGatewayID:          "27",
	Subnets:                    "28", //map[string]string
	ElasticIPAllocations:       "29", //map[string]string
	NatGateways:                "30", //map[string]string
	RouteTables:                "31", //map[string]string
	EcsClusterArn:              "32",
	VpcCidr:                    "33",
	Port:                       "34",
	HealthCheckPath:            "35",
	PublicSubnets:              "36", //[]string/primitive.A
	EcrRepositoryUri:           "37",
	DockerRepositoryUriWithTag: "38",
	EcsTaskExecutionRoleArn:    "39",
	PrivateSubnets:             "40", //[]string/primitive.A
	AlbSecurityGroupId:         "41",
	LoadBalancerArn:            "42",
	TargetGroupArn:             "43",
	EcsServiceArn:              "44",
	TaskDefinitionArn:          "45",
	InstallationId:             "46",
	//CpuArchitecture:         "47",
	ResponseHeaders:            "48", //[][]string/primitive.A
	Domains:                    "49", //[]string/primitive.A
	RedirectDomain:             "50", //[]string/primitive.A - 0th element is from and 1st element is to
	AcmCertificateArn:          "51",
	CertificateRegion:          "52",
	CertificateDomain:          "53",
	CertificateID:              "54",
	ParentDomain:               "55",
	CreateMultipleNats:         "56",
	ErrorPages:                 "57", //[][]string/primitive.A
	PreviewID:                  "58",
	IsPreview:                  "59",
	EcsClusterName:             "60",
	ShouldSendChatOutput:       "61",
	JobID:                      "62",
	SecretName:                 "63",
	SecretValue:                "64",
	IsPrivateRegistry:          "65",
	DeployedFromImage:          "66",
	IsPrivateService:           "67",
	DeploymentName:             "68",
	EnvironmentName:            "69",
	RdsEngine:                  "70",
	CpuMemoryRDSInstance:       "71",
	AllocatedStorage:           "72",
	MaxAllocatedStorage:        "73",
	UseMultiAz:                 "74",
	UseDeletionProtection:      "75",
	ApplyRdsChangesImmediately: "76",
	ShouldUpdatePassword:       "77",
	DockerFilePath:             "78",
	StartCommand:               "79",
	NixPacksUsernameKey:        "80",
	NixPacksPasswordKey:        "81",
	OrganizationIdFromJob:      "82",
	// 83–95 belonged to the removed automations feature; stored job documents may
	// still contain them — never reuse these numbers.
	IsSpa:                      "96",
	StartTime:                  "97",
	EndTime:                    "98",
	SearchPattern:              "99",
	JobOutput:                  "100",
	DebugGetDeploymentLogs:     "101",
	TaskID:                     "102",
	StepIndex:                  "103",
	TaskBranchName:             "104",
	Repositories:               "105",
	TaskTitle:                  "106",
	DashboardURL:               "107",
	AgentEnvVars:               "108",
	StepPrompt:                 "109",
	PreviousStepsSummary:       "110",
	Model:                      "111",
	MaxTurns:                   "112",
	TokenBudget:                "113",
	AgentboxImage:              "114",
	AgentType:                  "115",
	AdditionalAllowedHosts:     "116",
	ClaudeCodeVersion:          "117",
	CodexVersion:               "118",
	SessionUUID:                "119",
	AgentProvider:              "120",
	TaskAdditionalAllowedHosts: "121",
	ReviewParticipation:        "122",
	ReviewMustFixThresholds:    "123",
	ReviewSpec:                 "124",
	ReviewAgentType:            "125",
	ReviewModel:                "126",
	ReviewAgentEnvVars:         "127",
	ReviewAgentProvider:        "128",
	ReviewFixThresholds:        "129",
	RestartOnly:                "130",
	ReviewShadowEffort:         "131",
	RefreshInfraContext:        "132",
	RefreshRepoCatalog:         "133",
	ReviewLevel:                "134",
	QAModel:                    "135",
	QAAgentType:                "136",
	QAAgentEnvVars:             "137",
	QAAgentProvider:            "138",
	VerifyBrowserImage:         "139",
	ProductionQATargets:        "140",
	PreDeployCommand:           "141",
	TaskSecurityGroupIds:       "142",
	BuildSecrets:               "143",
	CloudMapNamespaceNames:     "144",
	ProductionWatchTargets:     "145",
	ProductionEvidence:         "146",
	DependencyBumpRequest:      "147",
	StartUpBumpSources:         "148",
	RebuildTaskPreviewBranches: "149",
	PreviewCertificateDomain:   "150",
}

func (k Key) Key() (string, error) {
	s, ok := keyMap[k]
	if !ok {
		return "", fmt.Errorf("error finding key for %s", k.String())
	}
	return s, nil
}
