package main

import (
  "os"
  "encoding/json"
  "context"
  "database/sql"
  "strings"
  "io/ioutil"
  "log"

  "github.com/thunderhead-labs/mls/utils"
  mTypes "github.com/thunderhead-labs/mls/types"

  "github.com/thunderhead-labs/stflip/types"

  "github.com/urfave/cli/v2"
)

type Config struct {
  MLSConfig *mTypes.MLSConfig `json:"mls_config"`
  BurnerConfig *types.BurnerConfig `json:"burner_config"`
  MinterConfig *types.MinterConfig `json:"minter_config"`
  OracleConfig *types.OracleConfig `json:"oracle_config"`
  LoggerConfig *utils.LoggerConfig `json:"logger_config"`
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
        Name: "config",
        Value: "config.json",
        Usage: "path to the configuration file",
      },
    },
    Name: "stflip",
    Usage: "stflip is a tool for managing the stflip protocol",
    Version: "0.0.1",
    Commands: []*cli.Command{
      {
        Name: "start",
        Usage: "start the stflip protocol",
        Action: func(c *cli.Context) error {
          configPath := c.String("config")
          start(configPath)
          return nil
        },
      },
      {
        Name: "initialize",
        Usage: "initialize the stflip protocol",
        Action: func(c *cli.Context) error {
          configPath := c.String("config")
          initialize(configPath)
          return nil
        },
      },
      { // add utility commands here
        Name: "util",
        Usage: "utility commands",
        Subcommands: []*cli.Command{
          {
            Name: "import-holders",
            Usage: "import holders from a txt file",
            Flags: []cli.Flag{
              &cli.StringFlag{
                Name: "file",
                Value: "holders.txt",
                Usage: "path to the file containing the holders",
              },
            },
            Action: func(c *cli.Context) error {
              configPath := c.String("config")
              filePath := c.String("file")
                
              // read file and split by newlines, create a slice of addresses
              file, err := ioutil.ReadFile(filePath)
              if err != nil {
                return err
              }

              db, err := loadDatabase(configPath)
              if err != nil {
                return err
              }

              addresses := strings.Split(string(file), "\n")

              for _, address := range addresses {
                if address == "" {
                  continue
                }
                // insert into the database
                _, err := db.Exec("INSERT INTO holders (address) VALUES (?)", address)
                if err != nil {
                  return err
                }
              }

              return nil
            },
          },
          {
            Name: "import-nodes",
            Usage: "import nodes from a txt file",
            Flags: []cli.Flag{
              &cli.StringFlag{
                Name: "file",
                Value: "nodes.txt",
                Usage: "path to the file containing the nodes",
              },
            },
            Action: func(c *cli.Context) error {
              configPath := c.String("config")
              filePath := c.String("file")
                
              // read file and split by newlines, create a slice of addresses
              file, err := ioutil.ReadFile(filePath)
              if err != nil {
                return err
              }

              db, err := loadDatabase(configPath)
              if err != nil {
                return err
              }

              addresses := strings.Split(string(file), "\n")

              for _, address := range addresses {
                if address == "" {
                  continue
                }
                // insert into the database
                _, err := db.Exec("INSERT INTO nodes (address) VALUES (?)", address)
                if err != nil {
                  return err
                }
              }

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

  minter := types.NewMinter(config.MinterConfig)
  burner := types.NewBurner(config.BurnerConfig)
  oracle := types.NewOracle(config.OracleConfig)
  logger := utils.NewLogger(config.LoggerConfig)

  mls := mTypes.NewMLS(ctx, config.MLSConfig, logger, minter, burner, oracle)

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

  mls := mTypes.NewMLS(ctx, config.MLSConfig, logger, nil, nil, nil)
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
