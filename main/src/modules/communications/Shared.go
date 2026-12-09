package communications

import (
	"GoChat/main/src/modules/security"
	"github.com/coder/websocket"
)

var PublicKey *ecdh.PublicKey
var PrivateKey *ecdh.PrivateKey
var err error

func AckConnection(conn *websocket.Conn){
	PublicKey,PrivateKey,err = security.CreateKeyPair()
	if err != nil{
		panic(err)
	}


	SendInsecureMessage(conn, string(PublicKey.Bytes()))



}

func SendMessage(conn *websocket.Conn, message string){
	encryptedMessage, err := security.EncryptMessage(...,message)
	if err != nil{
		panic(err)
	}
}


//Hi im Insecure
func SendInsecureMessage(conn *websocket.Conn, message string){
	// Send message without encryption
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := conn.Write(ctx,websocket.MessageText ,[]byte(message))
	if err != nil{
		panic(err)
	}

}

