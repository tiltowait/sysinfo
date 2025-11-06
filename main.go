package main

import (
	"fmt"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/fatih/color"
	"golang.org/x/sys/unix"
)

// red makes a string red.
var red = color.New(color.FgRed, color.Bold).SprintFunc()

// BeastiePrinter safely prints ASCII art alongside system info
type BeastiePrinter struct {
	lines []string
	index int
}

// NewBeastiePrinter creates a new BeastiePrinter
func NewBeastiePrinter() *BeastiePrinter {
	return &BeastiePrinter{
		lines: []string{
			"/\\,-'''''-,/\\",
			"\\_)       (_/",
			"|           |",
			"|           |",
			" ;         ; ",
			"  '-_____-' ",
		},
		index: 0,
	}
}

// Next returns the next Beastie line and safely handles overflow
func (b *BeastiePrinter) Next() string {
	if b.index >= len(b.lines) {
		// Return empty padding if we've run out of lines
		return "            "
	}
	line := b.lines[b.index]
	b.index++
	return line
}

// PrintLine prints a Beastie line alongside an info label and value
func (b *BeastiePrinter) PrintLine(label, value string) {
	fmt.Printf("%s\t%s\t%s\n", red(b.Next()), red(label), value)
}

// ByteSize represents a size in bytes with automatic formatting
type ByteSize uint64

// ToGB converts bytes to gigabytes
func (b ByteSize) ToGB() float64 {
	return float64(b) / 1024 / 1024 / 1024
}

// String returns a formatted string representation in GB with 1 decimal place
func (b ByteSize) String() string {
	return fmt.Sprintf("%.1fG", b.ToGB())
}

// InterfaceAddr represents an IP address.
type InterfaceAddr struct {
	Type string
	Addr string
}

func main() {
	printer := NewBeastiePrinter()

	// Memory
	if mem, err := getMemory(); err == nil {
		printer.PrintLine("Memory:", mem)
	}

	// Disk usage (ZFS root)
	if disk, err := getDiskUsage("/"); err == nil {
		printer.PrintLine("Disk:", disk)
	}

	// ZFS ARC usage
	if arc, err := getARC(); err == nil {
		printer.PrintLine("ARC:", arc)
	}

	// Network addresses
	if addrs, err := getInterfaceAddrs("igb0"); err == nil {
		for _, addr := range addrs {
			printer.PrintLine(addr.Type+":", addr.Addr)
		}
	}

	// Uptime
	if uptime, err := getUptime(); err == nil {
		printer.PrintLine("Uptime:", formatDuration(uptime))
	}
}

// Get uptime using kern.boottime sysctl
func getUptime() (time.Duration, error) {
	// tv := &unix.Timeval{}
	tv, err := unix.SysctlTimeval("kern.boottime")
	if err != nil {
		return 0, err
	}
	bootTime := time.Unix(tv.Sec, tv.Usec*1000)
	return time.Since(bootTime), nil
}

// getMemory gets memory stats using sysctls
func getMemory() (string, error) {
	pageSize, err := unix.SysctlUint32("hw.pagesize")
	if err != nil {
		return "", err
	}

	physMem, _ := unix.SysctlUint64("hw.realmem")
	arcSize, _ := unix.SysctlUint64("kstat.zfs.misc.arcstats.size")
	freePages, _ := unix.SysctlUint32("vm.stats.vm.v_free_count")

	freeBytes := uint64(freePages * pageSize)
	available := ByteSize(freeBytes + arcSize)
	used := ByteSize(physMem - (freeBytes + arcSize))
	physMemTotal := ByteSize(physMem)

	return fmt.Sprintf("%s / %.0fG (%s Avail)", used, physMemTotal.ToGB(), available), nil
}

// Get disk usage using statfs
func getDiskUsage(path string) (string, error) {
	var stat unix.Statfs_t
	if err := unix.Statfs(path, &stat); err != nil {
		return "", err
	}

	totalBytes, err := getZPoolSize("zroot")
	if err != nil {
		// UFS fallback
		totalBytes = stat.Blocks * uint64(stat.Bsize)
	}
	freeBytes := stat.Bfree * uint64(stat.Bsize)
	usedBytes := totalBytes - freeBytes

	total := ByteSize(totalBytes)
	used := ByteSize(usedBytes)
	usedPct := float64(usedBytes) / float64(totalBytes) * 100

	return fmt.Sprintf("%s / %s (%.1f%%)", used, total, usedPct), nil
}

// getZPoolSize gets the size of the ZPool in bytes.
func getZPoolSize(poolName string) (uint64, error) {
	out, err := exec.Command("zpool", "list", "-Hp", "-o", "size", poolName).Output()
	if err != nil {
		return 0, err
	}
	return strconv.ParseUint(strings.TrimSpace(string(out)), 10, 64)
}

// Get interface addresses
func getInterfaceAddrs(ifname string) ([]InterfaceAddr, error) {
	iface, err := net.InterfaceByName(ifname)
	if err != nil {
		return nil, err
	}

	addrs, err := iface.Addrs()
	if err != nil {
		return nil, err
	}

	var result []InterfaceAddr
	for _, addr := range addrs {
		ipnet, ok := addr.(*net.IPNet)
		if !ok {
			continue
		}

		if ipv4 := ipnet.IP.To4(); ipv4 != nil {
			result = append(result, InterfaceAddr{Type: "IPv4", Addr: ipv4.String()})
		} else if ipv6 := ipnet.IP.To16(); ipv6 != nil {
			if !ipv6.IsLinkLocalUnicast() {
				result = append(result, InterfaceAddr{Type: "IPv6", Addr: ipv6.String()})
			}
		}
	}

	return result, nil
}

// getARC gets ZFS ARC stats
func getARC() (string, error) {
	mfuSize, err := unix.SysctlUint64("kstat.zfs.misc.arcstats.mfu_size")
	if err != nil {
		// No ZFS, no ARC
		return "", err
	}
	mruSize, _ := unix.SysctlUint64("kstat.zfs.misc.arcstats.mru_size")
	arcSize, _ := unix.SysctlUint64("kstat.zfs.misc.arcstats.size")

	mfu := ByteSize(mfuSize)
	mru := ByteSize(mruSize)
	arc := ByteSize(arcSize)

	cachePct := float64(mfuSize) / float64(arcSize) * 100

	return fmt.Sprintf("%s Total, %s MFU, %s MRU (%.1f%%)", arc, mfu, mru, cachePct), nil
}

// formatDuration formats a time duration in days, hours, minutes.
func formatDuration(d time.Duration) string {
	days := int(d.Hours() / 24)
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	}
	return fmt.Sprintf("%dh %dm", hours, minutes)
}
