package common

import (
  "bytes"
  "crypto/aes"
  "crypto/cipher"
)

func EncryptAES128(plainText, key, iv []byte) ([]byte, error) {
  block, err := aes.NewCipher(key)
  if err != nil {
    return nil, err
  }
  blockSize := block.BlockSize()
  blockMode := cipher.NewCBCEncrypter(block, iv[:blockSize])

  origData := pkcs5Padding(plainText, blockSize)
  cipherText := make([]byte, len(origData))
  blockMode.CryptBlocks(cipherText, origData)
  return cipherText, nil
}

func DecryptAES128(cipherText, key, iv []byte) ([]byte, error) {
  block, err := aes.NewCipher(key)
  if err != nil {
    return nil, err
  }
  blockSize := block.BlockSize()
  blockMode := cipher.NewCBCDecrypter(block, iv[:blockSize])

  origData := make([]byte, len(cipherText))
  blockMode.CryptBlocks(origData, cipherText)
  origData = pkcs5UnPadding(origData)
  return origData, nil
}

func pkcs5Padding(cipherText []byte, blockSize int) []byte {
  padding := blockSize - len(cipherText)%blockSize
  padText := bytes.Repeat([]byte{byte(padding)}, padding)
  return append(cipherText, padText...)
}

func pkcs5UnPadding(origData []byte) []byte {
  length := len(origData)
  unPadding := int(origData[length-1])
  return origData[:(length - unPadding)]
}
