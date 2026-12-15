package actions

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/usace-cloud-compute/cc-go-sdk"
	. "github.com/usace-cloud-compute/seed-generator/internal/compute"
)

const (
	blockEventSeedGenerationActionName string = "block-event-seed-generation"
)

func init() {
	cc.ActionRegistry.RegisterAction(blockEventSeedGenerationActionName, &BlockEventSeedGenerationAction{})
}

type BlockEventSeedGenerationAction struct {
	cc.ActionRunnerBase
}

// Return configuration errors to the plugin logger instead of exiting inside the SDK.
func blockModelFromAttributes(attrs cc.PayloadAttributes) (BlockModel, error) {
	event, err := attrs.GetInt64("initial_event_seed")
	if err != nil {
		return BlockModel{}, errors.New("invalid initial_event_seed")
	}
	realization, err := attrs.GetInt64("initial_realization_seed")
	if err != nil {
		return BlockModel{}, errors.New("invalid initial_realization_seed")
	}
	plugins, err := attrs.GetStringSlice("plugins")
	if err != nil {
		return BlockModel{}, err
	}
	return BlockModel{InitialEventSeed: event, InitialRealizationSeed: realization, Plugins: plugins}, nil
}

func (bsg *BlockEventSeedGenerationAction) Run() error {
	action := bsg.Action
	pm := bsg.PluginManager
	eventGeneratorModel, err := blockModelFromAttributes(action.Attributes)
	if err != nil {
		return err
	}
	blockreader, err := action.IOManager.GetReader(cc.DataSourceOpInput{
		DataSourceName: "blockfile",
		PathKey:        "default",
	})
	if err != nil {
		return err
	}
	defer blockreader.Close()
	var blocks []Block
	err = json.NewDecoder(blockreader).Decode(&blocks)
	if err != nil {
		return err
	}

	eventNumber, err := strconv.Atoi(pm.EventIdentifier)
	if err != nil {
		return err
	}
	modelResult, err := eventGeneratorModel.Compute(eventNumber, blocks)
	if err != nil {
		return err
	}

	bytedata, err := json.Marshal(modelResult)
	if err != nil {
		return err
	}
	breader := bytes.NewReader(bytedata)
	_, err = action.Put(cc.PutOpInput{
		SrcReader: breader,
		DataSourceOpInput: cc.DataSourceOpInput{
			DataSourceName: "seeds",
			PathKey:        "default",
		},
	})
	return err
}
