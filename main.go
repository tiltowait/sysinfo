package main

import (
	"fmt"
	"net"
	"time"

	"github.com/fatih/color"
	"golang.org/x/sys/unix"
)

var red = color.New(color.FgRed, color.Bold).SprintFunc()

func main() {
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	// Memory
	if mem, err := getMemory(); err == nil {
		fmt.Printf("%s  %s\n", red("Memory:"), mem)
	}

	// Disk usage (ZFS root)
	if disk, err := getDiskUsage("/"); err == nil {
		fmt.Printf("%s    %s\n", red("Disk:"), disk)
	}

	// Network addresses
	if addrs, err := getInterfaceAddrs("igb0"); err == nil {
		for _, addr := range addrs {
			fmt.Printf("%s %s\n", red(addr.Type+":"), addr.Addr)
		}
	}

	// Uptime
	if uptime, err := getUptime(); err == nil {
		fmt.Printf("%s  %s\n", red("Uptime:"), formatDuration(uptime))
	}

	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
}

func humanReadable(pageSize, pages uint64) float64 {
	return float64(pages*pageSize) / 1024 / 1024 / 1024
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

	physMem, _ := unix.SysctlUint64("hw.physmem")
	arcSize, _ := unix.SysctlUint64("kstat.zfs.misc.arcstats.size")
	freePages, _ := unix.SysctlUint32("vm.stats.vm.v_free_count")

	freeBytes := uint64(freePages * pageSize)
	available := freeBytes + arcSize
	used := physMem - available

	physMemGB := humanReadable(1, physMem)
	availGB := humanReadable(1, available)
	usedGB := humanReadable(1, used)

	return fmt.Sprintf("%.1fG used / %.1fG (%.1fG avail)", usedGB, physMemGB, availGB), nil
}

// Get disk usage using statfs
func getDiskUsage(path string) (string, error) {
	var stat unix.Statfs_t
	if err := unix.Statfs(path, &stat); err != nil {
		return "", err
	}

	total := stat.Blocks * uint64(stat.Bsize)
	free := stat.Bfree * uint64(stat.Bsize)
	used := total - free

	totalGB := float64(total) / 1024 / 1024 / 1024
	usedGB := float64(used) / 1024 / 1024 / 1024
	usedPct := float64(used) / float64(total) * 100

	return fmt.Sprintf("%.1fG used / %.1fG total (%.1f%%)", usedGB, totalGB, usedPct), nil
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
			result = append(result, InterfaceAddr{Type: "IPv6", Addr: ipv6.String()})
		}
	}

	return result, nil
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
