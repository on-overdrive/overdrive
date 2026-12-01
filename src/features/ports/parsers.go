package ports

import (
	"encoding/csv"
	"strconv"
	"strings"
)

// parseNetstat reads the TCP listeners of `netstat -ano -p TCP`. Windows
// translates its headers but not its rows; a listening socket has no remote
// end, so its remote port is 0.
func parseNetstat(output string) []Listener {
	listeners := []Listener{}
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 || !strings.EqualFold(fields[0], "TCP") {
			continue
		}
		if !strings.HasSuffix(fields[2], ":0") {
			continue
		}
		address, port, ok := splitAddress(fields[1])
		processID, err := strconv.Atoi(fields[len(fields)-1])
		if !ok || err != nil {
			continue
		}
		listeners = append(listeners, Listener{Port: port, Address: address, ProcessID: processID})
	}
	return listeners
}

// parseTasklist reads the process names of `tasklist /fo csv /nh`.
func parseTasklist(output string) map[int]string {
	names := map[int]string{}
	reader := csv.NewReader(strings.NewReader(output))
	reader.FieldsPerRecord = -1
	records, _ := reader.ReadAll()
	for _, record := range records {
		if len(record) < 2 {
			continue
		}
		if processID, err := strconv.Atoi(strings.TrimSpace(record[1])); err == nil {
			names[processID] = record[0]
		}
	}
	return names
}

// parseLsof reads `lsof -nP -iTCP -sTCP:LISTEN -F pcn`: a "p" line opens a
// process, "c" names it and each "n" line is one of its listening addresses.
func parseLsof(output string) []Listener {
	listeners := []Listener{}
	var processID int
	var name string
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		value := line[1:]
		switch line[0] {
		case 'p':
			processID, _ = strconv.Atoi(value)
			name = ""
		case 'c':
			name = value
		case 'n':
			if address, port, ok := splitAddress(value); ok && processID > 0 {
				listeners = append(listeners, Listener{Port: port, Address: address, ProcessID: processID, ProcessName: name})
			}
		}
	}
	return listeners
}

// splitAddress splits "127.0.0.1:8080", "[::]:8080" or "*:8080".
func splitAddress(value string) (string, int, bool) {
	separator := strings.LastIndex(value, ":")
	if separator < 0 {
		return "", 0, false
	}
	port, err := strconv.Atoi(value[separator+1:])
	if err != nil || port <= 0 {
		return "", 0, false
	}
	return value[:separator], port, true
}
