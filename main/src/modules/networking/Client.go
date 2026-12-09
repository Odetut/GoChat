package networking

import (
	"GoChat/main/src/modules/communications"
	"GoChat/main/src/modules/utilities"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/coder/websocket"
)

// Init
const maximumClientWaitTime = 15 // seconds
const maxRetries = 3
const searchAddress = "255.255.255.255:8080" // Temporary port

func searchForServer() (*websocket.Conn, bool) {
	var TargetServerInfo *net.UDPAddr
	var BytesRead int
	RemoteAddress, err := net.ResolveUDPAddr("udp", searchAddress)
	if err != nil {
		panic(err)
	}

	fmt.Println("Looking for server...")
	connection, err := net.DialUDP("udp", nil, RemoteAddress)
	buffer := make([]byte, 1024)

	connection.Write([]byte(communications.Signature))
	connection.SetReadDeadline(time.Now().Add(maximumClientWaitTime * time.Second))
	BytesRead, TargetServerInfo, err = connection.ReadFromUDP(buffer)

	if err != nil {
		connection.Close()

		for Attempt := 1; Attempt <= maxRetries; Attempt++ {
			connection, err := net.DialUDP("udp", nil, RemoteAddress)
			connection.SetReadDeadline(time.Now().Add(maximumClientWaitTime * time.Second))
			connection.Write([]byte(communications.Signature))
			BytesRead, TargetServerInfo, err = connection.ReadFromUDP(buffer)

			if err != nil {
				//Error Handle

			} else {
				connection.Close()
				break
			}

		}
	}

	response := buffer[:BytesRead] // Check Server info to see compatibility
	var responsedata utilities.AppData

	if err := json.Unmarshal(response, &responsedata); err != nil {
		//Do stuff aka We failed now panic and say server is incompatible
	}

	//TODO: Check if server is compatible with client version
	OwnData,err := utilities.GetOwnAppData()
	if err != nil {
		panic(err)
	}

	OwnVersion := strings.Split(OwnData.Version, ".")
	ServerVersion := strings.Split(responsedata.Version, ".")

	if responsedata.Release != OwnData.Release{
		return nil,false

	} else if OwnVersion[0] != ServerVersion[0] {
		return nil,false
	} else if OwnVersion[1] != ServerVersion[1] {
		println("Warning: Server and client minor versions do not match. This may cause issues.")

	}
	ServerAddr := TargetServerInfo.String()
	ctx := context.Background()


	Server, _, err := websocket.Dial(ctx,"ws://"+ServerAddr+"/ws",nil)

	if err != nil {
		panic(err)
	}
	return Server, true
}

func Disconnect(connection *websocket.Conn) {
	fmt.Println("Disconnecting from server...")
	connection.Close(websocket.StatusNormalClosure, "Client disconnected")
}

// Starts looking for a server. Returns false if no server
func StartClient() (*websocket.Conn,bool) {
	connection, Success := searchForServer()

	if !Success {
		return nil, false
	}

	return connection,true
}
