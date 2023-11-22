package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"

	mTypes "github.com/thunderhead-labs/mls/types"
	"github.com/thunderhead-labs/mls/utils"
	"golang.org/x/crypto/ssh/terminal"

	"github.com/thunderhead-labs/mls-flip/types"

	"github.com/urfave/cli/v2"
)

type Config struct {
	MLSConfig     *mTypes.MLSConfig    `json:"mls_config"`
	BurnerConfig  *types.BurnerConfig  `json:"burner_config"`
	MinterConfig  *types.MinterConfig  `json:"minter_config"`
	OracleConfig  *types.OracleConfig  `json:"oracle_config"`
	RebaserConfig *types.RebaserConfig `json:"rebaser_config"`
	LoggerConfig  *utils.LoggerConfig  `json:"logger_config"`
}

// load the MLS configuration from the path
func LoadConfig(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	defer file.Close()

	decoder := json.NewDecoder(file)
	config := &Config{}
	err = decoder.Decode(config)
	if err != nil {
		return nil, err
	}

	return config, nil
}

func main() {
	// two commands: start, and initialize
	app := &cli.App{
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "config",
				Value: "config.json",
				Usage: "path to the configuration file",
			},
		},
		Name:    "stflip",
		Usage:   "stflip is a tool for managing the stflip protocol",
		Version: "0.1.0",
		Commands: []*cli.Command{
			{
				Name:  "start",
				Usage: "start the stflip protocol",
				Action: func(c *cli.Context) error {
					configPath := c.String("config")
					start(configPath)
					return nil
				},
			},
			{
				Name:  "initialize",
				Usage: "initialize the stflip protocol",
				Action: func(c *cli.Context) error {
					configPath := c.String("config")
					initialize(configPath)
					return nil
				},
			},
			{ // add utility commands here
				Name:  "util",
				Usage: "utility commands",
				Subcommands: []*cli.Command{
					{
						Name:  "encrypt",
						Usage: "encrypt a string",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:  "key",
								Usage: "key to use for encryption",
							},
							&cli.StringFlag{
								Name:  "value",
								Usage: "value to encrypt",
							},
						},
						Action: func(c *cli.Context) error {
							key := c.String("key")
							value := c.String("value")
							encrypted, err := encrypt(value, key)
							if err != nil {
								return err
							}
							fmt.Println(encrypted)
							return nil
						},
					},
					{
						Name:  "decrypt",
						Usage: "decrypt a string",
						Flags: []cli.Flag{
							&cli.StringFlag{
								Name:  "key",
								Usage: "key to use for encryption",
							},
							&cli.StringFlag{
								Name:  "value",
								Usage: "value to encrypt",
							},
						},
						Action: func(c *cli.Context) error {
							key := c.String("key")
							value := c.String("value")
							decrypted, err := decrypt(value, key)
							if err != nil {
								return err
							}
							fmt.Println(decrypted)
							return nil
						},
					},
				},
			},
		},
	}

	err := app.Run(os.Args)
	if err != nil {
		log.Fatal(err)
	}

	return
}

func start(configPath string) {
	ctx := context.Background()

	config, err := LoadConfig(configPath)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Enter rebaser encryption key: ")
	rebaserKey, err := terminal.ReadPassword(0)
	if err != nil {
		log.Fatal(err)
	}

	decrypted, err := decrypt(config.MLSConfig.RebaserPK, string(rebaserKey))
	if err != nil {
		log.Fatal(err)
	}

	config.MLSConfig.RebaserPK = decrypted

	minter := types.NewMinter(config.MinterConfig)
	burner := types.NewBurner(config.BurnerConfig)
	oracle := types.NewOracle(config.OracleConfig)
	rebaser := types.NewRebaser(config.RebaserConfig)
	logger := utils.NewLogger(config.LoggerConfig)

	mls := mTypes.NewMLS(ctx, config.MLSConfig, logger, minter, burner, oracle, rebaser)

	mls.CurrentTx = mls.DB.Begin()

	err = minter.Initialize(mls)
	if err != nil {
		logger.Fatal(err)
	}

	err = burner.Initialize(mls)
	if err != nil {
		log.Fatal(err)
	}

	err = oracle.Initialize(mls)
	if err != nil {
		log.Fatal(err)
	}

	err = rebaser.Initialize(mls)
	if err != nil {
		log.Fatal(err)
	}

	mls.CurrentTx.Commit()

	mls.InitializeState()
	mls.Start()
}

func initialize(configPath string) {
	ctx := context.Background()

	config, err := LoadConfig(configPath)
	if err != nil {
		log.Fatal(err)
	}

	logger := utils.NewLogger(config.LoggerConfig)

	mls := mTypes.NewMLS(ctx, config.MLSConfig, logger, nil, nil, nil, nil)
	mls.InitializeState()
}

func loadDatabase(configPath string) (*sql.DB, error) {
	// load the database from the config path (db_path)
	config, err := LoadConfig(configPath)
	if err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite3", config.MLSConfig.DBPath)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func encrypt(stringToEncrypt string, keyString string) (encryptedString string, err error) {
	key := []byte(keyString)
	plaintext := []byte(stringToEncrypt)

	block, err := aes.NewCipher(key)
	if err != nil {
		return
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return
	}

	nonce := make([]byte, aesGCM.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return
	}

	ciphertext := aesGCM.Seal(nonce, nonce, plaintext, nil)
	encryptedString = hex.EncodeToString(ciphertext)
	return
}

// decrypt from base64 to decrypted string
func decrypt(encryptedString string, keyString string) (decryptedString string, err error) {
	key := []byte(keyString)
	enc, _ := hex.DecodeString(encryptedString)

	block, err := aes.NewCipher(key)
	if err != nil {
		return
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return
	}

	nonceSize := aesGCM.NonceSize()
	nonce, ciphertext := enc[:nonceSize], enc[nonceSize:]

	plaintext, err := aesGCM.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return
	}

	decryptedString = string(plaintext)
	return
}
