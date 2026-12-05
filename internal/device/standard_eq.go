package device

import (
	"context"

	"github.com/hui1601/Quicky/internal/command"
	"github.com/hui1601/Quicky/internal/response"
)

func (c *StandardClient) ReadMaxEQCount() (byte, error) {
	ev, err := c.baseClient.sendAndWait(context.Background(),
		func(ev response.Event) bool { return ev.CmdID == 0x44 && len(ev.Raw) > 0 },
		func() error { return c.SendCommand(command.NewRequestDataCommand(0x44)) })
	if err != nil {
		return 0, err
	}
	return ev.Raw[0], nil
}

func (c *StandardClient) SetParametricEQ(preGainDB float64, bands []command.ParametricBand) error {
	return c.SendCommand(command.NewCustomEQCommand(preGainDB, bands))
}

func (c *StandardClient) ReadParametricEQ() (response.ParametricEQ, error) {
	ev, err := c.baseClient.sendAndWait(context.Background(),
		func(ev response.Event) bool {
			return ev.CmdID == 0x20 || ev.CmdID == 0x22 || ev.CmdID == 0x46 || ev.CmdID == 0x47
		},
		func() error { return c.SendCommand(command.NewRequestDataCommand(0x22)) })
	if err != nil {
		return response.ParametricEQ{}, err
	}
	return response.ParseParametricEQ(ev.CmdID, ev.Raw)
}

func (c *StandardClient) SetBESEQ(presetID int, preGainDB float64, bands []command.ParametricBand) error {
	return c.WriteEQ(command.BuildBESEQSetting(presetID, preGainDB, bands))
}

func (c *StandardClient) ReadBESEQ() (response.ParametricEQ, error) {
	data, err := c.ReadEQ()
	if err != nil {
		return response.ParametricEQ{}, err
	}
	eq, err := command.ParseBESEQSetting(data)
	if err != nil {
		return response.ParametricEQ{}, err
	}
	out := response.ParametricEQ{EQIndex: eq.EQIndex, MasterGainDB: eq.MasterGainDB}
	for _, band := range eq.Bands {
		out.Bands = append(out.Bands, response.ParametricBand{
			Freq: band.Freq, GainDB: band.GainDB, Q: band.Q, BandType: band.BandType,
		})
	}
	return out, nil
}
