package connector

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"nts-cli/channel"
	"os"
	"os/exec"
	"syscall"
)


type MpvCommand struct {
	Args []string `json:"command"`
}
type MpvMessage struct {
	EventType string `json:"event"`
	Data      any    `json:"data"`
	Error     string `json:"error"`
	RequestId uint8  `json:"request_id"`
}

var (
	conn    net.Conn
	encoder *json.Encoder
)

func InitPlayer(channel channel.Channel) error {
	fd, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		return err
	}
	appEnd := os.NewFile(uintptr(fd[0]), "nts-cli-ipc")
	mpvEnd := os.NewFile(uintptr(fd[1]), "mpv-ipc")

	conn, err = net.FileConn(appEnd)
	encoder = json.NewEncoder(conn)
	if err != nil {
		return err
	}

	go func() {
		decoder := json.NewDecoder(conn)
		for {
			response := MpvMessage{}

			if err := decoder.Decode(&response); err != nil {
				log.Fatal(err)
			}
		}
	}()

	if err = appEnd.Close(); err != nil {
		return err
	}

	cmd := exec.Command(
		"mpv",
		channel.GetUrl(),
		"--input-ipc-client=fd://3",
		"--no-terminal",
	)

	cmd.ExtraFiles = []*os.File{mpvEnd}

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return err
	}

	if err := mpvEnd.Close(); err != nil {
		log.Fatal(err)
	}

	return nil
}

func LoadStream(channel channel.Channel) {
	if err := encoder.Encode(MpvCommand{Args: []string{"loadfile", channel.GetUrl()}}); err != nil {
		fmt.Println(err.Error())
	}
}
