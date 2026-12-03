package gateway

import (
	"context"
	"testing"

	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestStateWithoutID(t *testing.T) {
	objectType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"id":   tftypes.String,
		"name": tftypes.String,
	}}
	state := func(id tftypes.Value) tftypes.Value {
		return tftypes.NewValue(objectType, map[string]tftypes.Value{
			"id":   id,
			"name": tftypes.NewValue(tftypes.String, "e2e"),
		})
	}
	withoutIDAttribute := tftypes.NewValue(
		tftypes.Object{AttributeTypes: map[string]tftypes.Type{"name": tftypes.String}},
		map[string]tftypes.Value{"name": tftypes.NewValue(tftypes.String, "e2e")},
	)

	cases := map[string]struct {
		state tftypes.Value
		want  bool
	}{
		"NoIDAttribute": {state: withoutIDAttribute, want: true},
		"NullID":        {state: state(tftypes.NewValue(tftypes.String, nil)), want: true},
		"UnknownID":     {state: state(tftypes.NewValue(tftypes.String, tftypes.UnknownValue)), want: true},
		"EmptyID":       {state: state(tftypes.NewValue(tftypes.String, "")), want: true},
		"PlaceholderID": {state: state(tftypes.NewValue(tftypes.String, emptyIDPlaceholder)), want: true},
		"ID":            {state: state(tftypes.NewValue(tftypes.String, "426627eb-1d56-4125-a60a-275633db7574")), want: false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := stateWithoutID(context.Background(), tc.state, rschema.Schema{})
			if err != nil {
				t.Fatalf("stateWithoutID: unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("stateWithoutID: want %t, got %t", tc.want, got)
			}
		})
	}
}
