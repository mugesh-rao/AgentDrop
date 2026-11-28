package protocol

const (
	ProtocolVersion = 3
	DaemonVersion   = "0.3.0"

	DefaultMCPEndpoint = "http://127.0.0.1:3939/mcp"
	DefaultMCPListen   = "127.0.0.1:3939"
	DefaultRelayURL    = "https://relay.agentdrop.co"

	MaxOpBatchCount = 256
	MaxOpBatchBytes = 1 << 20 // 1 MB
	MaxInlineOpSize = 16 << 10 // 16 KB
	EventBufferSize = 10000

	// Prefix constants for type-prefixed ULIDs
	PrefixUser       = "usr_"
	PrefixDevice     = "dev_"
	PrefixWorkspace  = "ws_"
	PrefixFolder     = "fld_"
	PrefixFile       = "fil_"
	PrefixVersion    = "ver_"
	PrefixTransfer   = "trf_"
	PrefixAssignment = "asg_"
	PrefixBranch     = "br_"
	PrefixAgent      = "agt_"
	PrefixRun        = "run_"
	PrefixDoc        = "doc_"
	PrefixOp         = "op_"
	PrefixAudit      = "aud_"
	PrefixNotify     = "ntf_"
	PrefixActivity   = "act_"
	PrefixInvite     = "inv_"

	// Token prefixes
	AgentTokenPrefix = "adk_agt_"
	UserKeyPrefix    = "adk_usr_"
	InviteKeyPrefix  = "adk_inv_"
)
