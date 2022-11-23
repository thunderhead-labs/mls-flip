package main

import (
  "os"
  "encoding/json"
  "context"

  "github.com/mandala/go-log"

  mTypes "github.com/thunderhead-labs/mls/types"

  "github.com/thunderhead-labs/stflip/types"

  "github.com/urfave/cli/v2"
)

var (
  logger = log.New(os.Stderr)
)

type Config struct {
  MLSConfig *mTypes.MLSConfig `json:"mls_config"`
  BurnerConfig *types.BurnerConfig `json:"burner_config"`
  MinterConfig *types.MinterConfig `json:"minter_config"`
  OracleConfig *types.OracleConfig `json:"oracle_config"`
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
    },
  }

  err := app.Run(os.Args)
  if err != nil {
    logger.Fatal(err)
  }

  return
}

func start(configPath string) {
  ctx := context.Background()

  config, err := LoadConfig(configPath)
  if err != nil {
    logger.Fatal(err)
  }

  minter := types.NewMinter(config.MinterConfig)
  burner := types.NewBurner(config.BurnerConfig)
  oracle := types.NewOracle(config.OracleConfig)

  mls := mTypes.NewMLS(ctx, config.MLSConfig, logger, minter, burner, oracle)

  err = minter.Initialize(mls)
  if err != nil {
    logger.Fatal(err)
  }

  err = burner.Initialize(mls)
  if err != nil {
    logger.Fatal(err)
  }

  err = oracle.Initialize(mls)
  if err != nil {
    logger.Fatal(err)
  }

  mls.Minter = minter
  mls.Burner = burner
  mls.Oracle = oracle

  mls.InitializeState()
  mls.Start()
}

func initialize(configPath string) {
  ctx := context.Background()

  config, err := LoadConfig(configPath)
  if err != nil {
    logger.Fatal(err)
  }

  mls := mTypes.NewMLS(ctx, config.MLSConfig, logger, nil, nil, nil)
  mls.InitializeState()
}

