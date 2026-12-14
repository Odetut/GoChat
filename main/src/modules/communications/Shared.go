package communications

import (
	"GoChat/main/src/modules/security"
	"github.com/coder/websocket"
	"encoding/json"
	"crypto/ecdh"
	"context"
	"time"
	"fmt"
)

var publicKey *ecdh.PublicKey
var privateKey *ecdh.PrivateKey
var err error
var EstablishedKey []byte

type Message struct{
	Type string `json:"type"`
	Content string `json:"content"`
	Metadata map[string]string `json:"metadata"`
}


func AckConnection(conn *websocket.Conn){
	//TODO: Move to main.go later
	publicKey,privateKey,err = security.CreateKeyPair()
	if err != nil{
		panic(err)
	}
	packagedMessage, err := PackageMessage("Init",string(publicKey.Bytes()),nil)
	if err != nil{
		panic(err)
	}

	//May make it so it takes the message as bytes cause it turns it back anayway
	SendInsecureMessage(conn, string(packagedMessage)) 

}

func SendMessage(conn *websocket.Conn, message string)(bool,error){
	packagedMessage, err := PackageMessage("message",message,nil)
	if err != nil{
		panic(err)
	}
	
	if len(EstablishedKey) == 0 {
		return false, fmt.Errorf("Key not established")
	}

	encryptedMessage, err := security.EncryptMessage(EstablishedKey,packagedMessage)
	if err != nil{
		return false, err
	}
	//TODO: Double Check later 
	err = conn.Write(context.Background(),websocket.MessageBinary,encryptedMessage)
	return err == nil, err
}


// "Hi im insecure", Sends a message without encryption, used for the initial handshake
func SendInsecureMessage(conn *websocket.Conn, message string){
	// Send message without encryption
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := conn.Write(ctx,websocket.MessageText ,[]byte(message))
	if err != nil{
		panic(err)
	}

}
// PackageMessage packages a message into a JSON byte slice
func PackageMessage(messageType string, messageContent string, metadata map[string]string) ([]byte,error){
	message := Message{
		Type: messageType,
		Content: messageContent,
		Metadata: metadata,
	}
	return json.Marshal(message)
}

func UnpackageMessage(messageBytes []byte) (*Message,error){
	var message Message
	err := json.Unmarshal(messageBytes, &message)
	if err != nil{
		return nil, err
	}
	return &message, nil
}


