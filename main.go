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

var red = color.New(color.FgRed, color.Bold).SprintFunc()

func main() {
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	beastie := []string{
		"/\\,-'''''-,/\\",
		"\\_)       (_/",
		"|           |",
		"|           |",
		" ;         ; ",
		"  '-_____-' ",
	}

	i := 0
	fmt.Printf("%s\t", red(beastie[i]))
	i += 1

	// Memory
	if mem, err := getMemory(); err == nil {
		fmt.Printf("%s\t%s\n", red("Memory:"), mem)
	}

	fmt.Printf("%s\t", red(beastie[i]))
	i += 1

	// Disk usage (ZFS root)
	if disk, err := getDiskUsage("/"); err == nil {
		fmt.Printf("%s\t%s\n", red("Disk:"), disk)
	}

	fmt.Printf("%s\t", red(beastie[i]))
	i += 1

	// ZFS ARC usage
	if arc, err := getARC(); err == nil {
		fmt.Printf("%s\t%s\n", red("ARC:"), arc)
	}

	fmt.Printf("%s\t", red(beastie[i]))
	i += 1

	// Network addresses
	if addrs, err := getInterfaceAddrs("igb0"); err == nil {
		for _, addr := range addrs {
			fmt.Printf("%s\t%s\n", red(addr.Type+":"), addr.Addr)
			fmt.Printf("%s\t", red(beastie[i]))
			i += 1
		}
	}

	// Uptime
	if uptime, err := getUptime(); err == nil {
		fmt.Printf("%s\t%s\n", red("Uptime:"), formatDuration(uptime))
	}

	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
}

func humanReadable(pages uint64) float64 {
	return float64(pages) / 1024 / 1024 / 1024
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
	available := freeBytes + arcSize
	used := physMem - available

	physMemGB := humanReadable(physMem)
	availGB := humanReadable(available)
	usedGB := humanReadable(used)

	return fmt.Sprintf("%.1fG used / %.0fG (%.1fG avail)", usedGB, physMemGB, availGB), nil
}

// Get disk usage using statfs
func getDiskUsage(path string) (string, error) {
	var stat unix.Statfs_t
	if err := unix.Statfs(path, &stat); err != nil {
		return "", err
	}

	total, err := getZPoolSize("zroot")
	if err != nil {
		// UFS fallback
		total = stat.Blocks * uint64(stat.Bsize)
	}
	free := stat.Bfree * uint64(stat.Bsize)
	used := total - free

	totalGB := float64(total) / 1024 / 1024 / 1024
	usedGB := float64(used) / 1024 / 1024 / 1024
	usedPct := float64(used) / float64(total) * 100

	return fmt.Sprintf("%.1fG used / %.1fG total (%.1f%%)", usedGB, totalGB, usedPct), nil
}

// getZPoolSize gets the size of the ZPool in bytes.
func getZPoolSize(poolName string) (uint64, error) {
	out, err := exec.Command("zpool", "list", "-Hp", "-o", "size", poolName).Output()
	if err != nil {
		return 0, err
	}
	return strconv.ParseUint(strings.TrimSpace(string(out)), 10, 64)
}

type InterfaceAddr struct {
	Type string
	Addr string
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

	mfuGB := humanReadable(mfuSize)
	mruGB := humanReadable(mruSize)
	arcGB := humanReadable(arcSize)

	percent := float64(mfuSize) / float64(arcSize) * 100

	return fmt.Sprintf("%.1fG Total, %.1fG MFU, %.1fG MRU (%.1f%%)", arcGB, mfuGB, mruGB, percent), nil
}

func formatDuration(d time.Duration) string {
	days := int(d.Hours() / 24)
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	}
	return fmt.Sprintf("%dh %dm", hours, minutes)
}
