package sshconnections

import (
	"strconv"
	"strings"
)

// connectTimeoutSeconds keeps an unreachable host from holding an agent.
const connectTimeoutSeconds = "10"

// connectionOptions are the options of ssh and scp for a connection. ssh asks
// the Overdrive executable for the password or, with a key, for its
// passphrase; batch mode would keep it from asking.
func connectionOptions(connection Connection) []string {
	options := []string{"-o", "BatchMode=no"}
	if !connection.usesPassword() {
		options = append(options, "-o", "PasswordAuthentication=no", "-o", "KbdInteractiveAuthentication=no",
			"-o", "NumberOfPasswordPrompts="+strconv.Itoa(passphrasePrompts))
	}
	return append(options, settingOptions(connection)...)
}

// settingOptions are the options of the settings the user saved.
func settingOptions(connection Connection) []string {
	options := []string{"-o", "ConnectTimeout=" + connectTimeoutSeconds}
	if connection.User != "" {
		options = append(options, "-o", "User="+connection.User)
	}
	if connection.Port > 0 {
		options = append(options, "-o", "Port="+strconv.Itoa(connection.Port))
	}
	if connection.usesPassword() {
		// Keys are left out: a host counts each one it refuses as an attempt.
		return append(options, "-o", "PreferredAuthentications=password,keyboard-interactive", "-o", "NumberOfPasswordPrompts=1")
	}
	if connection.IdentityFile != "" {
		options = append(options, "-i", connection.IdentityFile, "-o", "IdentitiesOnly=yes")
	}
	return options
}

// configurationArguments print the configuration ssh applies to the host.
func configurationArguments(connection Connection) []string {
	arguments := append([]string{"ssh", "-G"}, settingOptions(connection)...)
	return append(arguments, "--", connection.Host)
}

// sessionArguments open an interactive session for the user, who may type a
// password or a passphrase: no batch mode.
func sessionArguments(connection Connection) []string {
	arguments := append([]string{"ssh"}, settingOptions(connection)...)
	return append(arguments, "--", connection.Host)
}

// runArguments run a command on the host. The remote shell reads the
// command, as ssh always does.
func runArguments(connection Connection, command string) []string {
	arguments := append([]string{"ssh"}, connectionOptions(connection)...)
	return append(arguments, "-T", "--", connection.Host, command)
}

// uploadArguments copy a local file or folder to the host.
func uploadArguments(connection Connection, localPath string, remotePath string) []string {
	return copyArguments(connection, localPath, remoteLocation(connection, remotePath))
}

// downloadArguments copy a file or folder of the host to a local path.
func downloadArguments(connection Connection, remotePath string, localPath string) []string {
	return copyArguments(connection, remoteLocation(connection, remotePath), localPath)
}

func copyArguments(connection Connection, source string, target string) []string {
	arguments := append([]string{"scp", "-r"}, connectionOptions(connection)...)
	return append(arguments, "--", source, target)
}

// forwardArguments forward a port the host reaches to a port of the local
// loopback interface, until the process ends.
func forwardArguments(connection Connection, localPort int, remoteHost string, remotePort int) []string {
	arguments := append([]string{"ssh"}, connectionOptions(connection)...)
	specification := "127.0.0.1:" + strconv.Itoa(localPort) + ":" + bracketed(remoteHost) + ":" + strconv.Itoa(remotePort)
	return append(arguments, "-N", "-o", "ExitOnForwardFailure=yes", "-L", specification, "--", connection.Host)
}

func remoteLocation(connection Connection, path string) string {
	return bracketed(connection.Host) + ":" + path
}

// bracketed writes an IPv6 address the way ssh and scp read it next to a
// port or a path.
func bracketed(host string) string {
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		return "[" + host + "]"
	}
	return host
}
