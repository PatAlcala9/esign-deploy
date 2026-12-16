package middleware

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func decrypt(encrypted string) (string, error) {
  err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
 
	privateKeyFromEnv := os.Getenv("PRIVATE_KEY")
  
	ciphertext, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		return "", fmt.Errorf("decode ciphertext: %w", err)
	}

	block, _ := pem.Decode([]byte(privateKeyFromEnv))
	if block == nil {
		return "", errors.New("invalid private key PEM")
	}

	var privateKey *rsa.PrivateKey

	switch block.Type {
	case "PRIVATE KEY":
		key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return "", fmt.Errorf("parse PKCS#8 private key: %w", err)
		}

		var ok bool
		privateKey, ok = key.(*rsa.PrivateKey)
		if !ok {
			return "", errors.New("private key is not RSA")
		}

	case "RSA PRIVATE KEY":
		privateKey, err = x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return "", fmt.Errorf("parse PKCS#1 private key: %w", err)
		}

	default:
		return "", fmt.Errorf("unsupported PEM block type %q", block.Type)
	}

	plaintext, err := rsa.DecryptOAEP(
		sha256.New(),
		rand.Reader,
		privateKey,
		ciphertext,
		nil,
	)
	if err != nil {
		return "", fmt.Errorf("RSA-OAEP decryption: %w", err)
	}

	return string(plaintext), nil
}

func TokenChecker() gin.HandlerFunc {
	return func(c *gin.Context) {
    token := c.GetHeader("OCBO-Token")
    start := strings.Index(token, "ocbo=") + len("ocbo=")
    end := strings.LastIndex(token, "token")
  
    if token == "" {
     	c.JSON(http.StatusUnauthorized, gin.H{"error": "The request is missing an OCBO Token"})
     	c.Abort()
     	return
    }
  
    if start == -1 || end == -1 || start >= end {
     	c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid OCBO Token format"})
     	c.Abort()
     	return
    }
  
    extractedToken := token[start:end]
    extractedToken = strings.ReplaceAll(extractedToken, "~", "/")
        
    decrypted, err := decrypt(extractedToken)
    if err != nil {
     	c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid OCBO Token Value"})
     	c.Abort()
     	return
    }
      
    parts := strings.Split(decrypted, "-")
    partCount := len(parts)
    var finalRequest int
    var finalExpiration int
      
    if partCount == 4 {
     	requested := parts[2]
     	requestedNum, _ := strconv.Atoi(requested)
     	finalRequest = requestedNum
     	expiration := parts[3]
     	expirationNum, _ := strconv.Atoi(expiration)
     	finalExpiration = expirationNum
    } else {
     	requested := parts[3]
     	requestedNum, _ := strconv.Atoi(requested)
     	finalRequest = requestedNum
     	expiration := parts[4]
     	expirationNum, _ := strconv.Atoi(expiration)
     	finalExpiration = expirationNum
    }
  
    unix := strconv.FormatInt(time.Now().UTC().Unix(), 10)
    unixNum, _ := strconv.Atoi(unix)
      
    if finalRequest > finalExpiration {
     	c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid OCBO Token Value"})
     	c.Abort()
     	return
    }
    
    if unixNum > finalExpiration {
     	c.JSON(http.StatusUnauthorized, gin.H{"error": "OCBO Token Expired"})
     	c.Abort()
     	return
    }
  
   	c.Next()
	}
}
