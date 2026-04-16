package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"

	"github.com/koryndel/protocol"
)

type Client struct {
	conn   net.Conn
	reader *bufio.Reader
}

func NewClient() *Client {
	return &Client{
		reader: bufio.NewReader(os.Stdin),
	}
}

func (c *Client) connect(host string) error {
	conn, err := net.Dial("tcp", host+":9000")
	if err != nil {
		return err
	}
	c.conn = conn
	return nil
}

func (c *Client) send(msg protocol.Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	_, err = c.conn.Write(append(data, '\n'))
	return err
}

func (c *Client) receive() (protocol.Message, error) {
	var msg protocol.Message
	line, err := bufio.NewReader(c.conn).ReadBytes('\n')
	if err != nil {
		return msg, err
	}
	err = json.Unmarshal(line, &msg)
	return msg, err
}

func main() {
	client := NewClient()

	fmt.Println("=== Koryndel ===")
	fmt.Println("connecting to server...")

	if err := client.connect("178.104.168.191"); err != nil {
		log.Fatal("could not connect:", err)
	}
	fmt.Println("connected!")

	// simple command loop
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}

		switch scanner.Text() {
		case "ping":
			client.send(protocol.Message{Type: protocol.MsgPing})
			resp, _ := client.receive()
			fmt.Println("server:", resp.Type)

		case "login":
			fmt.Print("name: ")
			scanner.Scan()
			name := scanner.Text()

			client.send(protocol.Message{
				Type:    protocol.MsgLogin,
				Payload: protocol.LoginPayload{Name: name},
			})
			resp, _ := client.receive()
			fmt.Printf("server: %v\n", resp.Payload)

		case "quit", "exit":
			client.send(protocol.Message{Type: protocol.MsgLogout})
			fmt.Println("bye!")
			os.Exit(0)

		default:
			fmt.Println("commands: ping, quit")
		}
	}
}
