package secret

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"runtime/debug"

	"gophercises.local/secret/encrypt"
)

var debugFlag bool = true

type Secret struct {
	Key  string
	Path string
	mp   map[string]string
}

func FileVault(key string, path string) *Secret {
	return &Secret{Key: key, Path: path, mp: make(map[string]string)}
}

func debugFunc(err error) error {
	if debugFlag {
		log.Fatalln(string(debug.Stack()))
	}
	return err
}

func (s *Secret) load() (err error) {
	byteBuf, err := os.ReadFile(s.Path)
	if err != nil {
		if os.IsExist(err) {
			return debugFunc(err)
		}
		file, err := os.Create(s.Path)
		if err != nil {
			return debugFunc(err)
		}
		err = file.Close()
		if err != nil {
			return debugFunc(err)
		}
	}

	if len(byteBuf) != 0 {
		plainText, err := encrypt.Decrypt(s.Key, string(byteBuf))
		if err != nil {
			return debugFunc(err)
		}
		byteBuf = []byte(plainText)
		err = json.Unmarshal(byteBuf, &s.mp)
		if err != nil {
			return debugFunc(err)
		}
	}
	return nil
}

func (s *Secret) save() (err error) {
	byteBuf, err := json.Marshal(s.mp)
	if err != nil {
		return debugFunc(err)
	}

	hexText, err := encrypt.Encrypt(s.Key, string(byteBuf))
	if err != nil {
		return debugFunc(err)
	}
	byteBuf = []byte(hexText)

	err = os.WriteFile(s.Path, byteBuf, 0666)
	if err != nil {
		return debugFunc(err)
	}
	return nil
}

func (s *Secret) Set(key, value string) (err error) {
	err = s.load()
	if err != nil {
		return debugFunc(err)
	}
	s.mp[key] = value
	err = s.save()
	if err != nil {
		return debugFunc(err)
	}
	return nil
}

func (s *Secret) Get(key string) (val string, err error) {
	err = s.load()
	if err != nil {
		return "", debugFunc(err)
	}
	return s.mp[key], nil
}

func (s *Secret) List() (list string, err error) {
	err = s.load()
	if err != nil {
		return "", debugFunc(err)
	}
	for key, val := range s.mp {
		list += fmt.Sprintf("%s = %s\n", key, val)
	}
	return list, nil
}

func (s *Secret) Remove(key string) (err error) {
	err = s.load()
	if err != nil {
		return debugFunc(err)
	}
	delete(s.mp, key)
	err = s.save()
	if err != nil {
		return debugFunc(err)
	}
	return nil
}
