package actions

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/usace-cloud-compute/cc-go-sdk"
	. "github.com/usace-cloud-compute/seed-generator/internal/compute"
)

const (
	blockGenFixedLengthName string = "block-generation-fixed-length"
	blockGenerationName     string = "block-generation"
	defaultSeed             int64  = 1234
)

func init() {
	cc.ActionRegistry.RegisterAction(blockGenerationName, &BlockGenerationAction{})
	cc.ActionRegistry.RegisterAction(blockGenFixedLengthName, &BlockGenerationAction{})
}

type BlockGenerationAction struct {
	cc.ActionRunnerBase
}

func (bga *BlockGenerationAction) Run() error {
	action := bga.Action
	pm := bga.PluginManager
	fixedLength := false
	if action.Name == blockGenFixedLengthName {
		fixedLength = true
	}

	total, err := action.Attributes.GetInt64("target_total_events")
	if err != nil {
		return fmt.Errorf("invalid target_total_events")
	}
	perRealization, err := action.Attributes.GetInt("blocks_per_realization")
	if err != nil {
		return fmt.Errorf("invalid blocks_per_realization")
	}
	perBlock, err := action.Attributes.GetInt("target_events_per_block")
	if err != nil {
		return fmt.Errorf("invalid target_events_per_block")
	}
	seed, err := action.Attributes.GetInt64("seed")
	if err != nil {
		seed = defaultSeed
	}
	blockGenerator := BlockGenerator{
		TargetTotalEvents:    total,
		BlocksPerRealization: perRealization,
		TargetEventsPerBlock: perBlock,
		Seed:                 seed,
	}

	var blocks []Block
	if fixedLength {
		blocks = blockGenerator.GenerateBlocksFixedLength()
	} else {
		blocks = blockGenerator.GenerateBlocks()
	}

	bytedata, err := json.Marshal(blocks)
	if err != nil {
		return fmt.Errorf("could not encode blocks, %v", err)
	}
	outputDataset_name, err := action.Attributes.GetString("outputdataset_name")
	if err != nil {
		return fmt.Errorf("invalid outputdataset_name")
	}
	storeType, err := action.Attributes.GetString("store_type")
	if err != nil {
		return fmt.Errorf("invalid store_type")
	}
	if storeType == "eventstore" {
		recordset, err := cc.NewEventStoreRecordset(pm, &blocks, "eventstore", outputDataset_name)
		if err != nil {
			return fmt.Errorf("open block recordset: %w", err)
		}
		err = recordset.Create()
		if err != nil {
			return fmt.Errorf("create block recordset: %w", err)
		}
		err = recordset.Write(&blocks)
		if err != nil {
			return fmt.Errorf("write block recordset: %w", err)
		}
	} else {
		breader := bytes.NewReader(bytedata)
		_, err = pm.Put(cc.PutOpInput{
			SrcReader: breader,
			DataSourceOpInput: cc.DataSourceOpInput{
				DataSourceName: outputDataset_name,
				PathKey:        "default",
			},
		})
		if err != nil {
			return fmt.Errorf("write block file: %w", err)
		}
	}
	return nil
}
