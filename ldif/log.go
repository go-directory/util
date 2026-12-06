package ldif

import (
	"github.com/go-directory/common"
)

/*
Logger aliases the [common.Logger] interface.
*/
type Logger = common.Logger

/*
eventLogger stores the [Logger] instance meant to handle or discard
log events. Users may supply their own concrete [Logger] type if
desired.
*/
var eventLogger Logger

var genTimeNow = common.GenTimeNow

/*
[LogLevel] defines the desired degree of verbosity.

The value should be set in an additive or subtractive manner
according to the following available "verbosity bit values":

  - 1 (error) -- intended for very serious events
  - 2 (warning) -- intended for potentially serious events
  - 4 (trace) -- intended for deep-level events
  - 8 (info) -- intended for succinct informational events

For instance, to enable errors and info, set the value to nine
(9).

To test whether a particular logging level is set, evaluate via:

	LogLevel&uint16(8) != 0 // is "info" logging enabled?

A return value of true indicates the specified uint16 bit is set.
*/
var LogLevel uint16

const (
	// not to exceed uint16
	logError    uint16 = 1 << iota // 1
	logWarning                     // 2
	logTrace                       // 4
	logInfo                        // 8
	logMoreInfo                    // 16
)

/*
processEnvVarLogLevel sets the desired [LogLevel] if specified
through ENV vars. This function will not modify any [LogLevel]
that is explicitly set with a non-zero value.

If the ENV var read, when non zero, does not convert to a uint16
cleanly, this function will panic.
*/
func processEnvVarLogLevel() {
	panicOnErr := func(err error) {
		if err != nil {
			panic(err.Error())
		}
	}

	if LogLevel == 0 {
		// if LogLevel is not set explicitly in the above var,
		// see if there are ENV vars that may contain a loglevel.
		// If found, the value must fit within uint16 else the
		// lib will panic. Note that even when successfully set,
		// the LogLevel global won't be evaluated unless the
		// go build or go run command included the appropriate
		// -tags '...' statement(s).
		globalLL := getEnv("GODIR_LOGLEVEL")
		localLL := getEnv("GODIR_LDIF_LOGLEVEL")
		if localLL != "" {
			n, err := puint(localLL, 10, 16)
			panicOnErr(err)
			LogLevel = uint16(n)
		} else if globalLL != "" {
			n, err := puint(globalLL, 10, 16)
			panicOnErr(err)
			LogLevel = uint16(n)
		}
	}
}

func init() {
	processEnvVarLogLevel()
}
