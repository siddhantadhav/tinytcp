package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/siddhantadhav/tinytcp/tuntap"
)

func readLoop(fd int) {
	buf := make([]byte, 1500)

	for {
		n, err := tuntap.Read(fd, buf)
		if err != nil {
			log.Printf("read loop stopped: %v", err)
			return
		}

		fmt.Printf("--- packet: %d bytes ---\n", n)
		fmt.Print(hex.Dump(buf[:n]))
	}
}

func main() {
	fd, err := tuntap.Open()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("assigned index of file descriptor: %d\n", fd)

	err = tuntap.Attach(fd, "tun0")
	if err != nil {
		_ = tuntap.Close(fd)
		log.Fatal(err)
	}

	defer tuntap.Close(fd)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	go readLoop(fd)

	<-ctx.Done()

	fmt.Println("\nshutting down")
}
