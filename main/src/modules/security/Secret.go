package security

import (
	"crypto/aes"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"crypto/cipher"
)

// WORK IN PROGRESS
var PrivateKey *ecdh.PrivateKey
var PublicKey *ecdh.PublicKey

func CreateKeyPair() (*ecdh.PublicKey, *ecdh.PrivateKey, error){
	Curve := ecdh.X25519()

	PrivateKey,err := Curve.GenerateKey(rand.Reader)

	if err != nil{
		return nil,nil, err
	}

	PublicKey := PrivateKey.PublicKey()

	return PublicKey,PrivateKey,nil
}


func CalculateSecret(PrivateKey *ecdh.PrivateKey,OtherPublicKey *ecdh.PublicKey) ([]byte,error){
	return PrivateKey.ECDH(OtherPublicKey)
}

// Secret, Secret I wanna secret
func DeriveKey(Secret []byte) ([]byte,error){
	return hkdf.Key(sha256.New,Secret,nil,"GoChat Encryption Key",32)
}


func GetSalt() ([]byte,error){
	salt := make([]byte,32) 
	_,err := rand.Read(salt)

	if err != nil{
		return  nil,err
	}

	return salt,nil

}


func CreateKey() ([]byte,error){
	key := make([]byte,32) 
	if _,err := rand.Reader.Read(key); err != nil{
		return nil,err
	}

	return key,nil
}

func EncryptMessage(key []byte, Message string) ([]byte,error){
	messageBytes := []byte(Message)

	block,err := aes.NewCipher(key)
	if err != nil{
		return nil,err
	}

	gcm,err := cipher.NewGCM(block)

	if err != nil{
		return nil,err
	}

	Nonce := make([]byte,gcm.NonceSize())
	if _,err := rand.Reader.Read(Nonce); err != nil{
		return nil,err
	}
	
	ciphertext := gcm.Seal(Nonce,Nonce,messageBytes,nil)
	

	return ciphertext,nil

}

