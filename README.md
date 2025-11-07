# sysinfo

A simple, FreeBSD-tuned [`fastfetch`](https://github.com/fastfetch-cli/fastfetch) workalike that displays more accurate memory and disk stats, plus IP and uptime.

## Setup

```sh
go build .
```

## Sample output

```
$ sysinfo
/\,-'''''-,/\   Memory: 17.2G / 64G (46.8G Avail)
\_)       (_/   Disk:   59.2G / 418.0G (14.2%)
|           |   ARC:    43.7G Total, 33.6G MFU, 6.9G MRU (77.0%)
|           |   IPv6:   <Redacted>
 ;         ;    IPv4:   <Redacted>
  '-_____-'     Uptime: 14d 22h 17m
```
