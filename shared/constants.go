package shared

// Command types sent from server to beacon.
// Values match Cobalt Strike's protocol for compatibility reference.
const (
	CMD_TYPE_SHELL          uint32 = 78  // Execute shell command
	CMD_TYPE_SHELL_ANSI     uint32 = 79  // Execute shell command (ANSI output)
	CMD_TYPE_SLEEP          uint32 = 4   // Set sleep time and jitter
	CMD_TYPE_EXIT           uint32 = 3   // Terminate beacon
	CMD_TYPE_UPLOAD_START   uint32 = 10  // Start file upload
	CMD_TYPE_UPLOAD_CHUNK   uint32 = 67  // Upload file chunk
	CMD_TYPE_DOWNLOAD       uint32 = 11  // Download file from target
	CMD_TYPE_CANCEL_DOWNLOAD uint32 = 56 // Cancel ongoing download
	CMD_TYPE_LS             uint32 = 53  // List directory
	CMD_TYPE_CD             uint32 = 5   // Change directory
	CMD_TYPE_PWD            uint32 = 39  // Print working directory
	CMD_TYPE_MKDIR          uint32 = 54  // Create directory
	CMD_TYPE_RM             uint32 = 55  // Remove file
	CMD_TYPE_CP             uint32 = 57  // Copy file
	CMD_TYPE_MV             uint32 = 58  // Move file
	CMD_TYPE_PS             uint32 = 32  // Process list
	CMD_TYPE_KILL           uint32 = 38  // Kill process
	CMD_TYPE_INJECT         uint32 = 9   // Inject shellcode into process
	CMD_TYPE_SPAWN          uint32 = 34  // Spawn process and inject
	CMD_TYPE_SPAWNAS        uint32 = 36  // Spawn as specific user
	CMD_TYPE_SPAWNU         uint32 = 35  // Spawn under another process
	CMD_TYPE_KEYLOGGER_START uint32 = 30 // Start keylogger
	CMD_TYPE_KEYLOGGER_STOP  uint32 = 31 // Stop keylogger
	CMD_TYPE_KEYLOGGER_DUMP  uint32 = 92 // Dump keylogger buffer
	CMD_TYPE_SCREENSHOT      uint32 = 88 // Take screenshot
	CMD_TYPE_STEAL_TOKEN     uint32 = 19 // Steal token from process
	CMD_TYPE_MAKE_TOKEN      uint32 = 20 // Create token from credentials
	CMD_TYPE_REV2SELF        uint32 = 21 // Revert to original token
	CMD_TYPE_GETSYSTEM       uint32 = 14 // Get SYSTEM via named pipe
	CMD_TYPE_HASHDUMP        uint32 = 17 // Dump password hashes
	CMD_TYPE_PORTSCAN        uint32 = 61 // Port scan
	CMD_TYPE_NET_VIEW        uint32 = 51 // Network view
	CMD_TYPE_JOB_LIST        uint32 = 70 // List running jobs
	CMD_TYPE_JOB_KILL        uint32 = 71 // Kill a job
	CMD_TYPE_BOF_EXECUTE     uint32 = 100 // Execute BOF
	CMD_TYPE_INLINE_EXECUTE  uint32 = 101 // Execute inline BOF
	CMD_TYPE_EXEC_ASM        uint32 = 89  // Execute .NET assembly
	CMD_TYPE_SOCKS_START     uint32 = 43  // Start SOCKS proxy
	CMD_TYPE_SOCKS_STOP      uint32 = 44  // Stop SOCKS proxy
	CMD_TYPE_LINK            uint32 = 48  // Link to SMB/TCP beacon
	CMD_TYPE_UNLINK          uint32 = 49  // Unlink beacon
	CMD_TYPE_MODE            uint32 = 46  // Switch comm mode
)

// Callback types sent from beacon to server.
const (
	CALLBACK_OUTPUT      uint32 = 0  // ASCII output
	CALLBACK_OUTPUT_UTF8 uint32 = 32 // UTF-8 output
	CALLBACK_OUTPUT_OEM  uint32 = 30 // OEM output
	CALLBACK_ERROR       uint32 = 31 // Error message
	CALLBACK_FILE        uint32 = 2  // File data
	CALLBACK_FILE_WRITE  uint32 = 25 // File write chunk
	CALLBACK_POST_ERROR  uint32 = 13 // POST error
	CALLBACK_PROCESS_LIST uint32 = 17 // Process listing
	CALLBACK_SCREENSHOT  uint32 = 19 // Screenshot data
	CALLBACK_KEYLOG_DATA uint32 = 90 // Keylog data
	CALLBACK_NET_VIEW    uint32 = 22 // Network view data
	CALLBACK_PORT_SCAN   uint32 = 62 // Port scan results
	CALLBACK_HASHDUMP    uint32 = 18 // Hash dump data
	CALLBACK_JOB_RESULT  uint32 = 72 // Job output
)

// Beacon flag bits
const (
	FLAG_X64             uint32 = 1 << 0 // 64-bit beacon
	FLAG_HIGH_INTEGRITY  uint32 = 1 << 1 // Running as admin/SYSTEM
	FLAG_WOW64           uint32 = 1 << 2 // WoW64 process
	FLAG_UNICODE         uint32 = 1 << 3 // Unicode charset
)

// Magic bytes for protocol identification
var (
	// Metadata header magic (0xBEEF)
	MetadataMagic uint16 = 0xBEEF
	// Registration response magic
	RegistrationMagic uint32 = 0xBAADF00D
)

// Default configuration values
const (
	DefaultSleepMs    = 60000  // 60 seconds
	DefaultJitter     = 30     // 30%
	DefaultUserAgent  = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"
	DefaultGetURI     = "/load"
	DefaultSubmitURI  = "/submit.php"
	DefaultMaxGetSize = 1048576 // 1MB max GET response
)

// Encode/Decode types for C2 profile encoding
const (
	ENCODER_BASE64    uint32 = 0
	ENCODER_BASE64URL uint32 = 1
	ENCODER_NETBIOS   uint32 = 2
	ENCODER_NETBIOSU  uint32 = 3
	ENCODER_MASK      uint32 = 4
	ENCODER_HEX       uint32 = 5
)
