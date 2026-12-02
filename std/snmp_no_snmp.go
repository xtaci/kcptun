//go:build kcp_no_snmp

package std

func SnmpLogger(string, int) {}

func logSnmp() {}
