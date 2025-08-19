package discord

import (
	"fmt"
	"log/slog"
	"net"
)

type VoiceClient struct {
	IP   string
	Port int

	Conn *net.UDPConn

	logger *slog.Logger
}

func InitVoiceClient(ip string, port int, logger *slog.Logger) *VoiceClient {
	if logger == nil {
		logger = slog.Default()
	}
	return &VoiceClient{
		IP:     ip,
		Port:   port,
		logger: logger,
	}
}

func (client *VoiceClient) Connect() (*VoiceClient, error) {
	client.logger.Debug("Connecting", "ip", client.IP, "port", client.Port)
	addr := fmt.Sprintf("%s:%d", client.IP, client.Port)
	udpAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return nil, err
	}

	conn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		return nil, err
	}

	client.Conn = conn
	client.logger.Info("Connected", "ip", client.IP, "port", client.Port)

	return client, nil
}

func (client *VoiceClient) SendAudio(data []byte) error {
	if client.Conn == nil {
		return fmt.Errorf("not connected")
	}
	_, err := client.Conn.Write(data)
	return err
}

func (client *VoiceClient) Close() {
	if client.Conn != nil {
		client.Conn.Close()
	}
}
