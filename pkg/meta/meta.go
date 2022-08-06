package meta

var (
	// Name specifies the service name which can be added to
	// logs and tracing spans as a field and etc.
	// The value is updated at build time using the ldflags.
	Name = "unknown"

	// Version specifies the service version which can be added
	// to logs and tracing spans as a field and etc.
	// The value is updated at build time using the ldflags.
	Version = "development"
)
