package communications

import (
	"GoChat/main/src/modules/security"
	"github.com/coder/websocket"
	"crypto/ecdh"
	
)

// Not sensitive information
const Signature = "GoChat:494D-4147-4F43-4841-5443-4C49-454E-544D38"
var key []byte

func HandleAction(action string,Data []any)(any,error){
	
	switch action{
		case "Init":

			OtherPublicKey, ok := Data[0].(*ecdh.PublicKey)
        	if !ok {
            	return nil, nil
        	}
			Secret,err := security.CalculateSecret(security.PrivateKey,OtherPublicKey)
			if err != nil{
				return nil, err
			}
			
			key,err = security.DeriveKey(Secret)
			if err != nil{
				return nil, err
			}

		return key,nil

		case "Msg":
			// I wanna sandwich rn 
			//TODO: Decrypt and display message




	}
	return nil,nil
}