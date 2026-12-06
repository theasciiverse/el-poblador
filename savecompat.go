package main

// Saves written before upstream v0.4.0 hold the action log as plain strings
// ([]string); the game now keeps it as styled text ([]game.RichText), and
// gob refuses the mismatch. decodeOldSave reads such a save with a struct
// built from game.Game's exported fields, the log as []string, and copies
// it over, so a game saved with the previous release still continues.

import (
	"bytes"
	"encoding/gob"
	"reflect"

	"github.com/VichoReyes/el-poblador/game"
)

func decodeOldSave(data []byte) (*game.Game, error) {
	gt := reflect.TypeOf(game.Game{})
	var fields []reflect.StructField
	for i := 0; i < gt.NumField(); i++ {
		f := gt.Field(i)
		if !f.IsExported() {
			continue
		}
		if f.Name == "ActionLog" {
			f.Type = reflect.TypeOf([]string(nil))
		}
		f.Index, f.Offset = nil, 0
		fields = append(fields, f)
	}
	old := reflect.New(reflect.StructOf(fields))
	if err := gob.NewDecoder(bytes.NewReader(data)).Decode(old.Interface()); err != nil {
		return nil, err
	}
	var g game.Game
	gv, ov := reflect.ValueOf(&g).Elem(), old.Elem()
	for _, f := range fields {
		if f.Name == "ActionLog" {
			for _, line := range ov.FieldByName(f.Name).Interface().([]string) {
				g.ActionLog = append(g.ActionLog, game.RichText{{Text: line}})
			}
			continue
		}
		gv.FieldByName(f.Name).Set(ov.FieldByName(f.Name))
	}
	return &g, nil
}
