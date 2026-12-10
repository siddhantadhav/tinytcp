// Package tuntap provides access to Linux TUN/TAP virtual network interfaces.
package tuntap

import (
	"fmt"

	"golang.org/x/sys/unix"
)

// Open opens /dev/net/tun and returns a new file descriptor
// that is not yet attached to any interface.
func Open() (int, error) {
	fd, err := unix.Open("/dev/net/tun", unix.O_RDWR|unix.O_CLOEXEC, 0)
	if err != nil {
		return -1, fmt.Errorf("open /dev/net/tun: %w", err)
	}
	return fd, nil
}

// Attach attaches fd to the TUN interface with the given name,
// creating the interface if it does not exist.
func Attach(fd int, interfaceName string) error {
	ifreq, err := unix.NewIfreq(interfaceName)
	if err != nil {
		return fmt.Errorf("ifreq %s: %w", interfaceName, err)
	}

	// TUN mode (IP packets), without the 4-byte packet info header.
	ifreq.SetUint16(unix.IFF_TUN | unix.IFF_NO_PI)

	if err := unix.IoctlIfreq(fd, unix.TUNSETIFF, ifreq); err != nil {
		return fmt.Errorf("attach %s: %w", interfaceName, err)
	}
	return nil
}

// Close closes the file descriptor
func Close(fd int) error {
	err := unix.Close(fd)
	if err != nil {
		return fmt.Errorf("close fd %d: %w", fd, err)
	}
	return nil
}

// Read reads one packet from the interface attached to fd into buf.
// Each call returns exactly one packet. It returns the number of bytes
// copied, which is the packet's length; the packet is buf[:n].
//
// buf should be at least the interface's MTU (1500 by default).
// A packet larger than buf is truncated.
//
// Read blocks until a packet is available. On error it returns 0
// and the error.
func Read(fd int, buf []byte) (int, error) {
	n, err := unix.Read(fd, buf)
	if err != nil {
		return 0, fmt.Errorf("read fd %d: %w", fd, err)
	}
	return n, nil
}

// Write sends the packet in buf to the kernel, which processes it as
// if it had been received on the interface attached to fd.
//
// buf must contain exactly one complete packet (an IP packet for TUN).
// It returns the number of bytes written. A successful write only means
// the kernel accepted the bytes; a malformed packet (for example, one
// with a bad checksum) may still be dropped silently.
//
// On error it returns 0 and the error.
func Write(fd int, buf []byte) (int, error) {
	n, err := unix.Write(fd, buf)
	if err != nil {
		return 0, fmt.Errorf("write fd %d: %w", fd, err)
	}
	return n, nil
}
