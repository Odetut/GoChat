package networking

import (
	"GoChat/main/src/modules/utilities"
	"encoding/json"
	"fmt"
	"net"
	"time"
	"github.com/coder/websocket"
)


const maximumWaitTime = 15 // seconds
const address = "0.0.0.0:8080" // Temporary port

type Client struct{
	UUID string
	ClientSocket any // Change to coder/websocket tcp type
	Key []byte

}

var ConnectedClients = make(map[string]Client)



func startDiscovery(){

	conn, err:= net.ListenUDP(address,nil)

	if err != nil{
		panic(err)
	}
	
	for{
		buffer := make([]byte,1024)
		BytesRead,_,_ := conn.ReadFromUDP(buffer)
		// Purposely hangs as we wait for a client(Would run on its own goroutine)

		response := buffer[:BytesRead]

		if string(response) == "GOCHAT"{
			//Respond to client with servers appdata.

			// Dont need info as they will connect via tcp which is more relaible
			conn.Write([]byte(utilities.AppInfo))
			// If they dont recieve it they will retrigger 
		}
	}

}

func handleConnection(Conn any){ // Handle TCP and registrarion

}






func StartServer() {
	fmt.Println("Starting server...")
}