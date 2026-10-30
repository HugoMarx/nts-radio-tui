package connector

import (
	"encoding/json"
	"log"
	"net"
	"os"
	"os/exec"
	"syscall"

	"nts-cli/channel"

	tea "charm.land/bubbletea/v2"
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
	conn     net.Conn
	encoder  *json.Encoder
	debug, _ = tea.LogToFile("debug.log", "debug")
)

func InitPlayer(channel channel.NTSChannel) error {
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

			err := decoder.Decode(&response)
			if err != nil {
				log.Println(err)
				return
			}

			log.Println(response)
		}
	}()

	if err = appEnd.Close(); err != nil {
		return err
	}

	cmd := exec.Command(
		"mpv",
		channel.StreamUrl,
		"--input-ipc-client=fd://3",
		"--no-input-terminal",
		"--msg-level=statusline=no",
		"--idle",
	)

	cmd.ExtraFiles = []*os.File{mpvEnd}

	cmd.Stdout = debug
	cmd.Stderr = debug

	if err := cmd.Start(); err != nil {
		return err
	}

	if err := mpvEnd.Close(); err != nil {
		return err
	}

	return nil
}

func LoadStream(channel channel.NTSChannel) {
	if err := encoder.Encode(MpvCommand{Args: []string{"loadfile", channel.StreamUrl}}); err != nil {
		log.Println(err.Error())
	}
}

func Mute() {
	if err := encoder.Encode(MpvCommand{Args: []string{"cycle", "mute"}}); err != nil {
		log.Println(err.Error())
	}
}

func GetMetadata() {
	if err := encoder.Encode(MpvCommand{Args: []string{"get_property", "metadata"}}); err != nil {
		log.Println(err)
	}
}
