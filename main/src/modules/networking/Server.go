package networking

import (
	"GoChat/main/src/modules/communications"
	"GoChat/main/src/modules/utilities"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"time"
	"crypto/rand"
	"github.com/coder/websocket"
)


const maximumWaitTime = 15 // seconds
const address = "0.0.0.0:8080" // Temporary port

type Client struct{
	ClientSocket *websocket.Conn 
	Key []byte

}

var ConnectedClients = make(map[string]Client)



func startDiscovery(){

	conn, err:= net.ListenUDP(
		"udp",
		&net.UDPAddr{
			IP:   net.ParseIP(address),
			Port: 8080,
		},
		
	)

	if err != nil{
		panic(err)
	}
	
	for{
		buffer := make([]byte,1024)
		BytesRead,ClientAddr,_ := conn.ReadFromUDP(buffer)
		// Purposely hangs as we wait for a client(Would run on its own goroutine)

		response := buffer[:BytesRead]

		if string(response) == communications.Signature{
			//Respond to client with servers appdata.
			// If they dont recieve it they will retrigger 
			
			conn.WriteToUDP([]byte(utilities.AppInfo), ClientAddr)
			
		}
	}

}

func handleConnection(w http.ResponseWriter, r *http.Request)(*websocket.Conn){ // Handle TCP and registration
	connection,err := websocket.Accept(w,r,nil)
	if err != nil{
		fmt.Println("Error accepting connection:", err)
		return nil
	}
	return connection
}

func HTTPHandler(w http.ResponseWriter, r *http.Request) {
    connection := handleConnection(w, r)

    if connection == nil {
        return
    }

    
	ConnectedClients[rand.Text()] = Client{
		ClientSocket: connection}
}




func StartServer() {
	fmt.Println("Starting server...")
}