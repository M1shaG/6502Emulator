package tests

import (
	CPU6502 "nesem/6502"
	Bus "nesem/bus"
	"testing"
)

// ADC Immediate
func TestADCImmediateCanADD(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NonZeroNonNegativeValue", true, 0x20, 0x20, 0x41, false, false, false, false},
		{"NoCarryIn", false, 0x20, 0x10, 0x30, false, false, false, false},
		{"ZeroValue", false, 0x00, 0x00, 0x00, false, true, false, false},
		{"ZeroFromCarryOut", true, 0x00, 0xFF, 0x00, true, true, false, false},
		{"NegativeResultNoOverflow", false, 0x80, 0x01, 0x81, false, false, true, false},
		{"CarryOutAndOverflow", true, 0x83, 0xA9, 0x2D, true, false, false, true},
		{"PosPlusPosOverflow", false, 0x50, 0x50, 0xA0, false, false, true, true},
		{"CarryInCausesOverflow", true, 0x00, 0x7F, 0x80, false, false, true, true},
		{"NegPlusNegZeroOverflow", false, 0x80, 0x80, 0x00, true, true, false, true},
		{"NegPlusNegNoOverflow", true, 0xFF, 0xFF, 0xFF, true, false, true, false},
		{"PosPlusNegCarryNoOverflow", false, 0xD0, 0x50, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0x69 // ADC Immediate
			bus.RAM[0x0001] = tc.valMem

			cpu.Reset()
			cpu.A = tc.valReg
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 10 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// ADC Zero Page
func TestADCZeroPageCanADD(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NonZeroNonNegativeValue", true, 0x20, 0x20, 0x41, false, false, false, false},
		{"NoCarryIn", false, 0x20, 0x10, 0x30, false, false, false, false},
		{"ZeroValue", false, 0x00, 0x00, 0x00, false, true, false, false},
		{"ZeroFromCarryOut", true, 0x00, 0xFF, 0x00, true, true, false, false},
		{"NegativeResultNoOverflow", false, 0x80, 0x01, 0x81, false, false, true, false},
		{"CarryOutAndOverflow", true, 0x83, 0xA9, 0x2D, true, false, false, true},
		{"PosPlusPosOverflow", false, 0x50, 0x50, 0xA0, false, false, true, true},
		{"CarryInCausesOverflow", true, 0x00, 0x7F, 0x80, false, false, true, true},
		{"NegPlusNegZeroOverflow", false, 0x80, 0x80, 0x00, true, true, false, true},
		{"NegPlusNegNoOverflow", true, 0xFF, 0xFF, 0xFF, true, false, true, false},
		{"PosPlusNegCarryNoOverflow", false, 0xD0, 0x50, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0x65 // ADC Zero Page
			bus.RAM[0x0001] = 0x10
			bus.RAM[0x0010] = tc.valMem

			cpu.Reset()
			cpu.A = tc.valReg
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 11 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// ADC Zero Page X
func TestADCZeroPageXCanADD(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NonZeroNonNegativeValue", true, 0x20, 0x20, 0x41, false, false, false, false},
		{"NoCarryIn", false, 0x20, 0x10, 0x30, false, false, false, false},
		{"ZeroValue", false, 0x00, 0x00, 0x00, false, true, false, false},
		{"ZeroFromCarryOut", true, 0x00, 0xFF, 0x00, true, true, false, false},
		{"NegativeResultNoOverflow", false, 0x80, 0x01, 0x81, false, false, true, false},
		{"CarryOutAndOverflow", true, 0x83, 0xA9, 0x2D, true, false, false, true},
		{"PosPlusPosOverflow", false, 0x50, 0x50, 0xA0, false, false, true, true},
		{"CarryInCausesOverflow", true, 0x00, 0x7F, 0x80, false, false, true, true},
		{"NegPlusNegZeroOverflow", false, 0x80, 0x80, 0x00, true, true, false, true},
		{"NegPlusNegNoOverflow", true, 0xFF, 0xFF, 0xFF, true, false, true, false},
		{"PosPlusNegCarryNoOverflow", false, 0xD0, 0x50, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0x75 // ADC Zero Page X
			bus.RAM[0x0001] = 0x10
			bus.RAM[0x0014] = tc.valMem

			cpu.Reset()
			cpu.A = tc.valReg
			cpu.X = 0x04
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 12 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// ADC Absolute
func TestADCAbsoluteCanADD(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NonZeroNonNegativeValue", true, 0x20, 0x20, 0x41, false, false, false, false},
		{"NoCarryIn", false, 0x20, 0x10, 0x30, false, false, false, false},
		{"ZeroValue", false, 0x00, 0x00, 0x00, false, true, false, false},
		{"ZeroFromCarryOut", true, 0x00, 0xFF, 0x00, true, true, false, false},
		{"NegativeResultNoOverflow", false, 0x80, 0x01, 0x81, false, false, true, false},
		{"CarryOutAndOverflow", true, 0x83, 0xA9, 0x2D, true, false, false, true},
		{"PosPlusPosOverflow", false, 0x50, 0x50, 0xA0, false, false, true, true},
		{"CarryInCausesOverflow", true, 0x00, 0x7F, 0x80, false, false, true, true},
		{"NegPlusNegZeroOverflow", false, 0x80, 0x80, 0x00, true, true, false, true},
		{"NegPlusNegNoOverflow", true, 0xFF, 0xFF, 0xFF, true, false, true, false},
		{"PosPlusNegCarryNoOverflow", false, 0xD0, 0x50, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0x6D // ADC Absolute
			bus.RAM[0x0001] = 0xF0
			bus.RAM[0x0002] = 0x52
			bus.RAM[0x52F0] = tc.valMem

			cpu.Reset()
			cpu.A = tc.valReg
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 12 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// ADC Absolute X
func TestADCAbsoluteXCanADD(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NonZeroNonNegativeValue", true, 0x20, 0x20, 0x41, false, false, false, false},
		{"NoCarryIn", false, 0x20, 0x10, 0x30, false, false, false, false},
		{"ZeroValue", false, 0x00, 0x00, 0x00, false, true, false, false},
		{"ZeroFromCarryOut", true, 0x00, 0xFF, 0x00, true, true, false, false},
		{"NegativeResultNoOverflow", false, 0x80, 0x01, 0x81, false, false, true, false},
		{"CarryOutAndOverflow", true, 0x83, 0xA9, 0x2D, true, false, false, true},
		{"PosPlusPosOverflow", false, 0x50, 0x50, 0xA0, false, false, true, true},
		{"CarryInCausesOverflow", true, 0x00, 0x7F, 0x80, false, false, true, true},
		{"NegPlusNegZeroOverflow", false, 0x80, 0x80, 0x00, true, true, false, true},
		{"NegPlusNegNoOverflow", true, 0xFF, 0xFF, 0xFF, true, false, true, false},
		{"PosPlusNegCarryNoOverflow", false, 0xD0, 0x50, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0x7D // ADC Absolute X
			bus.RAM[0x0001] = 0xF0
			bus.RAM[0x0002] = 0x52
			bus.RAM[0x52FC] = tc.valMem

			cpu.Reset()
			cpu.A = tc.valReg
			cpu.X = 0x0C
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 12 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

func TestADCAbsoluteXPageCrossedCanADD(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NonZeroNonNegativeValue", true, 0x20, 0x20, 0x41, false, false, false, false},
		{"NoCarryIn", false, 0x20, 0x10, 0x30, false, false, false, false},
		{"ZeroValue", false, 0x00, 0x00, 0x00, false, true, false, false},
		{"ZeroFromCarryOut", true, 0x00, 0xFF, 0x00, true, true, false, false},
		{"NegativeResultNoOverflow", false, 0x80, 0x01, 0x81, false, false, true, false},
		{"CarryOutAndOverflow", true, 0x83, 0xA9, 0x2D, true, false, false, true},
		{"PosPlusPosOverflow", false, 0x50, 0x50, 0xA0, false, false, true, true},
		{"CarryInCausesOverflow", true, 0x00, 0x7F, 0x80, false, false, true, true},
		{"NegPlusNegZeroOverflow", false, 0x80, 0x80, 0x00, true, true, false, true},
		{"NegPlusNegNoOverflow", true, 0xFF, 0xFF, 0xFF, true, false, true, false},
		{"PosPlusNegCarryNoOverflow", false, 0xD0, 0x50, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0x7D // ADC Absolute X
			bus.RAM[0x0001] = 0xFF
			bus.RAM[0x0002] = 0x52
			bus.RAM[0x5300] = tc.valMem

			cpu.Reset()
			cpu.A = tc.valReg
			cpu.X = 0x01
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 13 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// ADC Absolute Y
func TestADCAbsoluteYCanADD(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NonZeroNonNegativeValue", true, 0x20, 0x20, 0x41, false, false, false, false},
		{"NoCarryIn", false, 0x20, 0x10, 0x30, false, false, false, false},
		{"ZeroValue", false, 0x00, 0x00, 0x00, false, true, false, false},
		{"ZeroFromCarryOut", true, 0x00, 0xFF, 0x00, true, true, false, false},
		{"NegativeResultNoOverflow", false, 0x80, 0x01, 0x81, false, false, true, false},
		{"CarryOutAndOverflow", true, 0x83, 0xA9, 0x2D, true, false, false, true},
		{"PosPlusPosOverflow", false, 0x50, 0x50, 0xA0, false, false, true, true},
		{"CarryInCausesOverflow", true, 0x00, 0x7F, 0x80, false, false, true, true},
		{"NegPlusNegZeroOverflow", false, 0x80, 0x80, 0x00, true, true, false, true},
		{"NegPlusNegNoOverflow", true, 0xFF, 0xFF, 0xFF, true, false, true, false},
		{"PosPlusNegCarryNoOverflow", false, 0xD0, 0x50, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0x79 // ADC Absolute Y
			bus.RAM[0x0001] = 0xF0
			bus.RAM[0x0002] = 0x52
			bus.RAM[0x52FC] = tc.valMem

			cpu.Reset()
			cpu.A = tc.valReg
			cpu.Y = 0x0C
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 12 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

func TestADCAbsoluteYPageCrossedCanADD(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NonZeroNonNegativeValue", true, 0x20, 0x20, 0x41, false, false, false, false},
		{"NoCarryIn", false, 0x20, 0x10, 0x30, false, false, false, false},
		{"ZeroValue", false, 0x00, 0x00, 0x00, false, true, false, false},
		{"ZeroFromCarryOut", true, 0x00, 0xFF, 0x00, true, true, false, false},
		{"NegativeResultNoOverflow", false, 0x80, 0x01, 0x81, false, false, true, false},
		{"CarryOutAndOverflow", true, 0x83, 0xA9, 0x2D, true, false, false, true},
		{"PosPlusPosOverflow", false, 0x50, 0x50, 0xA0, false, false, true, true},
		{"CarryInCausesOverflow", true, 0x00, 0x7F, 0x80, false, false, true, true},
		{"NegPlusNegZeroOverflow", false, 0x80, 0x80, 0x00, true, true, false, true},
		{"NegPlusNegNoOverflow", true, 0xFF, 0xFF, 0xFF, true, false, true, false},
		{"PosPlusNegCarryNoOverflow", false, 0xD0, 0x50, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0x79 // ADC Absolute Y
			bus.RAM[0x0001] = 0xFF
			bus.RAM[0x0002] = 0x52
			bus.RAM[0x5300] = tc.valMem

			cpu.Reset()
			cpu.A = tc.valReg
			cpu.Y = 0x01
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 13 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// ADC Indirect X
func TestADCIndirectXCanADD(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NonZeroNonNegativeValue", true, 0x20, 0x20, 0x41, false, false, false, false},
		{"NoCarryIn", false, 0x20, 0x10, 0x30, false, false, false, false},
		{"ZeroValue", false, 0x00, 0x00, 0x00, false, true, false, false},
		{"ZeroFromCarryOut", true, 0x00, 0xFF, 0x00, true, true, false, false},
		{"NegativeResultNoOverflow", false, 0x80, 0x01, 0x81, false, false, true, false},
		{"CarryOutAndOverflow", true, 0x83, 0xA9, 0x2D, true, false, false, true},
		{"PosPlusPosOverflow", false, 0x50, 0x50, 0xA0, false, false, true, true},
		{"CarryInCausesOverflow", true, 0x00, 0x7F, 0x80, false, false, true, true},
		{"NegPlusNegZeroOverflow", false, 0x80, 0x80, 0x00, true, true, false, true},
		{"NegPlusNegNoOverflow", true, 0xFF, 0xFF, 0xFF, true, false, true, false},
		{"PosPlusNegCarryNoOverflow", false, 0xD0, 0x50, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0x61 // ADC Indirect X
			bus.RAM[0x0001] = 0x02
			bus.RAM[0x0006] = 0xF0
			bus.RAM[0x0007] = 0x52
			bus.RAM[0x52F0] = tc.valMem

			cpu.Reset()
			cpu.A = tc.valReg
			cpu.X = 0x04
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 14 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// ADC Indirect Y
func TestADCIndirectYCanADD(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NonZeroNonNegativeValue", true, 0x20, 0x20, 0x41, false, false, false, false},
		{"NoCarryIn", false, 0x20, 0x10, 0x30, false, false, false, false},
		{"ZeroValue", false, 0x00, 0x00, 0x00, false, true, false, false},
		{"ZeroFromCarryOut", true, 0x00, 0xFF, 0x00, true, true, false, false},
		{"NegativeResultNoOverflow", false, 0x80, 0x01, 0x81, false, false, true, false},
		{"CarryOutAndOverflow", true, 0x83, 0xA9, 0x2D, true, false, false, true},
		{"PosPlusPosOverflow", false, 0x50, 0x50, 0xA0, false, false, true, true},
		{"CarryInCausesOverflow", true, 0x00, 0x7F, 0x80, false, false, true, true},
		{"NegPlusNegZeroOverflow", false, 0x80, 0x80, 0x00, true, true, false, true},
		{"NegPlusNegNoOverflow", true, 0xFF, 0xFF, 0xFF, true, false, true, false},
		{"PosPlusNegCarryNoOverflow", false, 0xD0, 0x50, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0x71 // ADC Indirect Y
			bus.RAM[0x0001] = 0x10
			bus.RAM[0x0010] = 0xF0
			bus.RAM[0x0011] = 0x52
			bus.RAM[0x52F4] = tc.valMem

			cpu.Reset()
			cpu.A = tc.valReg
			cpu.Y = 0x04
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 13 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// ADC Indirect Y
func TestADCIndirectYPageCrossedCanADD(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NonZeroNonNegativeValue", true, 0x20, 0x20, 0x41, false, false, false, false},
		{"NoCarryIn", false, 0x20, 0x10, 0x30, false, false, false, false},
		{"ZeroValue", false, 0x00, 0x00, 0x00, false, true, false, false},
		{"ZeroFromCarryOut", true, 0x00, 0xFF, 0x00, true, true, false, false},
		{"NegativeResultNoOverflow", false, 0x80, 0x01, 0x81, false, false, true, false},
		{"CarryOutAndOverflow", true, 0x83, 0xA9, 0x2D, true, false, false, true},
		{"PosPlusPosOverflow", false, 0x50, 0x50, 0xA0, false, false, true, true},
		{"CarryInCausesOverflow", true, 0x00, 0x7F, 0x80, false, false, true, true},
		{"NegPlusNegZeroOverflow", false, 0x80, 0x80, 0x00, true, true, false, true},
		{"NegPlusNegNoOverflow", true, 0xFF, 0xFF, 0xFF, true, false, true, false},
		{"PosPlusNegCarryNoOverflow", false, 0xD0, 0x50, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0x71 // ADC Indirect Y
			bus.RAM[0x0001] = 0x10
			bus.RAM[0x0010] = 0xFF
			bus.RAM[0x0011] = 0x52
			bus.RAM[0x5300] = tc.valMem

			cpu.Reset()
			cpu.A = tc.valReg
			cpu.Y = 0x01
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 14 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// SBC Immediate
func TestSBCImmediateCanSubtract(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NoBorrowIn", true, 0x10, 0x50, 0x40, true, false, false, false},
		{"BorrowIn", false, 0x10, 0x50, 0x3F, true, false, false, false},
		{"ZeroResult", true, 0x10, 0x10, 0x00, true, true, false, false},
		{"ZeroResultFromBorrowIn", false, 0x0F, 0x10, 0x00, true, true, false, false},
		{"ZeroMinusZero", true, 0x00, 0x00, 0x00, true, true, false, false},
		{"BorrowOut", true, 0x20, 0x10, 0xF0, false, false, true, false},
		{"ZeroMinusOne", true, 0x01, 0x00, 0xFF, false, false, true, false},
		{"ZeroMinusZeroWithBorrow", false, 0x00, 0x00, 0xFF, false, false, true, false},
		{"NegMinusPosOverflow", true, 0x01, 0x80, 0x7F, true, false, false, true},
		{"BorrowInCausesOverflow", false, 0x00, 0x80, 0x7F, true, false, false, true},
		{"PosMinusNegOverflow", true, 0xFF, 0x7F, 0x80, false, false, true, true},
		{"PosMinusNegOverflow2", true, 0xB0, 0x50, 0xA0, false, false, true, true},
		{"NegMinusNegNoOverflow", true, 0xF0, 0xD0, 0xE0, false, false, true, false},
		{"NegMinusNegPositiveResult", true, 0xD0, 0xF0, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xE9 // SBC Immediate
			bus.RAM[0x0001] = tc.valMem

			cpu.Reset()
			cpu.A = tc.valReg
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 10 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// SBC Zero Page
func TestSBCZeroPageCanSubtract(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NoBorrowIn", true, 0x10, 0x50, 0x40, true, false, false, false},
		{"BorrowIn", false, 0x10, 0x50, 0x3F, true, false, false, false},
		{"ZeroResult", true, 0x10, 0x10, 0x00, true, true, false, false},
		{"ZeroResultFromBorrowIn", false, 0x0F, 0x10, 0x00, true, true, false, false},
		{"ZeroMinusZero", true, 0x00, 0x00, 0x00, true, true, false, false},
		{"BorrowOut", true, 0x20, 0x10, 0xF0, false, false, true, false},
		{"ZeroMinusOne", true, 0x01, 0x00, 0xFF, false, false, true, false},
		{"ZeroMinusZeroWithBorrow", false, 0x00, 0x00, 0xFF, false, false, true, false},
		{"NegMinusPosOverflow", true, 0x01, 0x80, 0x7F, true, false, false, true},
		{"BorrowInCausesOverflow", false, 0x00, 0x80, 0x7F, true, false, false, true},
		{"PosMinusNegOverflow", true, 0xFF, 0x7F, 0x80, false, false, true, true},
		{"PosMinusNegOverflow2", true, 0xB0, 0x50, 0xA0, false, false, true, true},
		{"NegMinusNegNoOverflow", true, 0xF0, 0xD0, 0xE0, false, false, true, false},
		{"NegMinusNegPositiveResult", true, 0xD0, 0xF0, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xE5 // SBC Zero Page
			bus.RAM[0x0001] = 0x10
			bus.RAM[0x0010] = tc.valMem

			cpu.Reset()
			cpu.A = tc.valReg
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 11 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// SBC Zero Page X
func TestSBCZeroPageXCanSubtract(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NoBorrowIn", true, 0x10, 0x50, 0x40, true, false, false, false},
		{"BorrowIn", false, 0x10, 0x50, 0x3F, true, false, false, false},
		{"ZeroResult", true, 0x10, 0x10, 0x00, true, true, false, false},
		{"ZeroResultFromBorrowIn", false, 0x0F, 0x10, 0x00, true, true, false, false},
		{"ZeroMinusZero", true, 0x00, 0x00, 0x00, true, true, false, false},
		{"BorrowOut", true, 0x20, 0x10, 0xF0, false, false, true, false},
		{"ZeroMinusOne", true, 0x01, 0x00, 0xFF, false, false, true, false},
		{"ZeroMinusZeroWithBorrow", false, 0x00, 0x00, 0xFF, false, false, true, false},
		{"NegMinusPosOverflow", true, 0x01, 0x80, 0x7F, true, false, false, true},
		{"BorrowInCausesOverflow", false, 0x00, 0x80, 0x7F, true, false, false, true},
		{"PosMinusNegOverflow", true, 0xFF, 0x7F, 0x80, false, false, true, true},
		{"PosMinusNegOverflow2", true, 0xB0, 0x50, 0xA0, false, false, true, true},
		{"NegMinusNegNoOverflow", true, 0xF0, 0xD0, 0xE0, false, false, true, false},
		{"NegMinusNegPositiveResult", true, 0xD0, 0xF0, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xF5 // SBC Zero Page X
			bus.RAM[0x0001] = 0x10
			bus.RAM[0x0014] = tc.valMem

			cpu.Reset()
			cpu.X = 0x04
			cpu.A = tc.valReg
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 12 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// SBC Absolute
func TestSBCAbsoluteCanSubtract(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NoBorrowIn", true, 0x10, 0x50, 0x40, true, false, false, false},
		{"BorrowIn", false, 0x10, 0x50, 0x3F, true, false, false, false},
		{"ZeroResult", true, 0x10, 0x10, 0x00, true, true, false, false},
		{"ZeroResultFromBorrowIn", false, 0x0F, 0x10, 0x00, true, true, false, false},
		{"ZeroMinusZero", true, 0x00, 0x00, 0x00, true, true, false, false},
		{"BorrowOut", true, 0x20, 0x10, 0xF0, false, false, true, false},
		{"ZeroMinusOne", true, 0x01, 0x00, 0xFF, false, false, true, false},
		{"ZeroMinusZeroWithBorrow", false, 0x00, 0x00, 0xFF, false, false, true, false},
		{"NegMinusPosOverflow", true, 0x01, 0x80, 0x7F, true, false, false, true},
		{"BorrowInCausesOverflow", false, 0x00, 0x80, 0x7F, true, false, false, true},
		{"PosMinusNegOverflow", true, 0xFF, 0x7F, 0x80, false, false, true, true},
		{"PosMinusNegOverflow2", true, 0xB0, 0x50, 0xA0, false, false, true, true},
		{"NegMinusNegNoOverflow", true, 0xF0, 0xD0, 0xE0, false, false, true, false},
		{"NegMinusNegPositiveResult", true, 0xD0, 0xF0, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xED // SBC Absolute
			bus.RAM[0x0001] = 0xF0
			bus.RAM[0x0002] = 0x52
			bus.RAM[0x52F0] = tc.valMem

			cpu.Reset()
			cpu.A = tc.valReg
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 12 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// SBC Absolute X
func TestSBCAbsoluteXCanSubtract(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NoBorrowIn", true, 0x10, 0x50, 0x40, true, false, false, false},
		{"BorrowIn", false, 0x10, 0x50, 0x3F, true, false, false, false},
		{"ZeroResult", true, 0x10, 0x10, 0x00, true, true, false, false},
		{"ZeroResultFromBorrowIn", false, 0x0F, 0x10, 0x00, true, true, false, false},
		{"ZeroMinusZero", true, 0x00, 0x00, 0x00, true, true, false, false},
		{"BorrowOut", true, 0x20, 0x10, 0xF0, false, false, true, false},
		{"ZeroMinusOne", true, 0x01, 0x00, 0xFF, false, false, true, false},
		{"ZeroMinusZeroWithBorrow", false, 0x00, 0x00, 0xFF, false, false, true, false},
		{"NegMinusPosOverflow", true, 0x01, 0x80, 0x7F, true, false, false, true},
		{"BorrowInCausesOverflow", false, 0x00, 0x80, 0x7F, true, false, false, true},
		{"PosMinusNegOverflow", true, 0xFF, 0x7F, 0x80, false, false, true, true},
		{"PosMinusNegOverflow2", true, 0xB0, 0x50, 0xA0, false, false, true, true},
		{"NegMinusNegNoOverflow", true, 0xF0, 0xD0, 0xE0, false, false, true, false},
		{"NegMinusNegPositiveResult", true, 0xD0, 0xF0, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xFD // SBC Absolute X
			bus.RAM[0x0001] = 0xF0
			bus.RAM[0x0002] = 0x52
			bus.RAM[0x52FC] = tc.valMem

			cpu.Reset()
			cpu.X = 0x0C
			cpu.A = tc.valReg
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 12 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

func TestSBCAbsoluteXPageBoundaryCanSubtract(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NoBorrowIn", true, 0x10, 0x50, 0x40, true, false, false, false},
		{"BorrowIn", false, 0x10, 0x50, 0x3F, true, false, false, false},
		{"ZeroResult", true, 0x10, 0x10, 0x00, true, true, false, false},
		{"ZeroResultFromBorrowIn", false, 0x0F, 0x10, 0x00, true, true, false, false},
		{"ZeroMinusZero", true, 0x00, 0x00, 0x00, true, true, false, false},
		{"BorrowOut", true, 0x20, 0x10, 0xF0, false, false, true, false},
		{"ZeroMinusOne", true, 0x01, 0x00, 0xFF, false, false, true, false},
		{"ZeroMinusZeroWithBorrow", false, 0x00, 0x00, 0xFF, false, false, true, false},
		{"NegMinusPosOverflow", true, 0x01, 0x80, 0x7F, true, false, false, true},
		{"BorrowInCausesOverflow", false, 0x00, 0x80, 0x7F, true, false, false, true},
		{"PosMinusNegOverflow", true, 0xFF, 0x7F, 0x80, false, false, true, true},
		{"PosMinusNegOverflow2", true, 0xB0, 0x50, 0xA0, false, false, true, true},
		{"NegMinusNegNoOverflow", true, 0xF0, 0xD0, 0xE0, false, false, true, false},
		{"NegMinusNegPositiveResult", true, 0xD0, 0xF0, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xFD // SBC Absolute X
			bus.RAM[0x0001] = 0xFF
			bus.RAM[0x0002] = 0x52
			bus.RAM[0x5300] = tc.valMem

			cpu.Reset()
			cpu.X = 0x01
			cpu.A = tc.valReg
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 13 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// SBC Absolute Y
func TestSBCAbsoluteYCanSubtract(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NoBorrowIn", true, 0x10, 0x50, 0x40, true, false, false, false},
		{"BorrowIn", false, 0x10, 0x50, 0x3F, true, false, false, false},
		{"ZeroResult", true, 0x10, 0x10, 0x00, true, true, false, false},
		{"ZeroResultFromBorrowIn", false, 0x0F, 0x10, 0x00, true, true, false, false},
		{"ZeroMinusZero", true, 0x00, 0x00, 0x00, true, true, false, false},
		{"BorrowOut", true, 0x20, 0x10, 0xF0, false, false, true, false},
		{"ZeroMinusOne", true, 0x01, 0x00, 0xFF, false, false, true, false},
		{"ZeroMinusZeroWithBorrow", false, 0x00, 0x00, 0xFF, false, false, true, false},
		{"NegMinusPosOverflow", true, 0x01, 0x80, 0x7F, true, false, false, true},
		{"BorrowInCausesOverflow", false, 0x00, 0x80, 0x7F, true, false, false, true},
		{"PosMinusNegOverflow", true, 0xFF, 0x7F, 0x80, false, false, true, true},
		{"PosMinusNegOverflow2", true, 0xB0, 0x50, 0xA0, false, false, true, true},
		{"NegMinusNegNoOverflow", true, 0xF0, 0xD0, 0xE0, false, false, true, false},
		{"NegMinusNegPositiveResult", true, 0xD0, 0xF0, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xF9 // SBC Absolute Y
			bus.RAM[0x0001] = 0xF0
			bus.RAM[0x0002] = 0x52
			bus.RAM[0x52FC] = tc.valMem

			cpu.Reset()
			cpu.Y = 0x0C
			cpu.A = tc.valReg
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 12 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

func TestSBCAbsoluteYPageBoundaryCanSubtract(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NoBorrowIn", true, 0x10, 0x50, 0x40, true, false, false, false},
		{"BorrowIn", false, 0x10, 0x50, 0x3F, true, false, false, false},
		{"ZeroResult", true, 0x10, 0x10, 0x00, true, true, false, false},
		{"ZeroResultFromBorrowIn", false, 0x0F, 0x10, 0x00, true, true, false, false},
		{"ZeroMinusZero", true, 0x00, 0x00, 0x00, true, true, false, false},
		{"BorrowOut", true, 0x20, 0x10, 0xF0, false, false, true, false},
		{"ZeroMinusOne", true, 0x01, 0x00, 0xFF, false, false, true, false},
		{"ZeroMinusZeroWithBorrow", false, 0x00, 0x00, 0xFF, false, false, true, false},
		{"NegMinusPosOverflow", true, 0x01, 0x80, 0x7F, true, false, false, true},
		{"BorrowInCausesOverflow", false, 0x00, 0x80, 0x7F, true, false, false, true},
		{"PosMinusNegOverflow", true, 0xFF, 0x7F, 0x80, false, false, true, true},
		{"PosMinusNegOverflow2", true, 0xB0, 0x50, 0xA0, false, false, true, true},
		{"NegMinusNegNoOverflow", true, 0xF0, 0xD0, 0xE0, false, false, true, false},
		{"NegMinusNegPositiveResult", true, 0xD0, 0xF0, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xF9 // SBC Absolute Y
			bus.RAM[0x0001] = 0xFF
			bus.RAM[0x0002] = 0x52
			bus.RAM[0x5300] = tc.valMem

			cpu.Reset()
			cpu.Y = 0x01
			cpu.A = tc.valReg
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 13 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// SBC Indirect X
func TestSBCIndirectXCanSubtract(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NoBorrowIn", true, 0x10, 0x50, 0x40, true, false, false, false},
		{"BorrowIn", false, 0x10, 0x50, 0x3F, true, false, false, false},
		{"ZeroResult", true, 0x10, 0x10, 0x00, true, true, false, false},
		{"ZeroResultFromBorrowIn", false, 0x0F, 0x10, 0x00, true, true, false, false},
		{"ZeroMinusZero", true, 0x00, 0x00, 0x00, true, true, false, false},
		{"BorrowOut", true, 0x20, 0x10, 0xF0, false, false, true, false},
		{"ZeroMinusOne", true, 0x01, 0x00, 0xFF, false, false, true, false},
		{"ZeroMinusZeroWithBorrow", false, 0x00, 0x00, 0xFF, false, false, true, false},
		{"NegMinusPosOverflow", true, 0x01, 0x80, 0x7F, true, false, false, true},
		{"BorrowInCausesOverflow", false, 0x00, 0x80, 0x7F, true, false, false, true},
		{"PosMinusNegOverflow", true, 0xFF, 0x7F, 0x80, false, false, true, true},
		{"PosMinusNegOverflow2", true, 0xB0, 0x50, 0xA0, false, false, true, true},
		{"NegMinusNegNoOverflow", true, 0xF0, 0xD0, 0xE0, false, false, true, false},
		{"NegMinusNegPositiveResult", true, 0xD0, 0xF0, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xE1 // SBC Indirect X
			bus.RAM[0x0001] = 0x02
			bus.RAM[0x0006] = 0xF0
			bus.RAM[0x0007] = 0x52
			bus.RAM[0x52F0] = tc.valMem

			cpu.Reset()
			cpu.X = 0x04
			cpu.A = tc.valReg
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 14 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// SBC Indirect Y
func TestSBCIndirectYCanSubtract(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NoBorrowIn", true, 0x10, 0x50, 0x40, true, false, false, false},
		{"BorrowIn", false, 0x10, 0x50, 0x3F, true, false, false, false},
		{"ZeroResult", true, 0x10, 0x10, 0x00, true, true, false, false},
		{"ZeroResultFromBorrowIn", false, 0x0F, 0x10, 0x00, true, true, false, false},
		{"ZeroMinusZero", true, 0x00, 0x00, 0x00, true, true, false, false},
		{"BorrowOut", true, 0x20, 0x10, 0xF0, false, false, true, false},
		{"ZeroMinusOne", true, 0x01, 0x00, 0xFF, false, false, true, false},
		{"ZeroMinusZeroWithBorrow", false, 0x00, 0x00, 0xFF, false, false, true, false},
		{"NegMinusPosOverflow", true, 0x01, 0x80, 0x7F, true, false, false, true},
		{"BorrowInCausesOverflow", false, 0x00, 0x80, 0x7F, true, false, false, true},
		{"PosMinusNegOverflow", true, 0xFF, 0x7F, 0x80, false, false, true, true},
		{"PosMinusNegOverflow2", true, 0xB0, 0x50, 0xA0, false, false, true, true},
		{"NegMinusNegNoOverflow", true, 0xF0, 0xD0, 0xE0, false, false, true, false},
		{"NegMinusNegPositiveResult", true, 0xD0, 0xF0, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xF1 // SBC Indirect Y
			bus.RAM[0x0001] = 0x10
			bus.RAM[0x0010] = 0xF0
			bus.RAM[0x0011] = 0x52
			bus.RAM[0x52F4] = tc.valMem

			cpu.Reset()
			cpu.Y = 0x04
			cpu.A = tc.valReg
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 13 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

func TestSBCIndirectYPageBoundaryCanSubtract(t *testing.T) {
	tests := []struct {
		name                       string
		carryIn                    bool
		valMem, valReg             byte
		wantA                      byte
		wantC, wantZ, wantN, wantV bool
	}{
		{"NoBorrowIn", true, 0x10, 0x50, 0x40, true, false, false, false},
		{"BorrowIn", false, 0x10, 0x50, 0x3F, true, false, false, false},
		{"ZeroResult", true, 0x10, 0x10, 0x00, true, true, false, false},
		{"ZeroResultFromBorrowIn", false, 0x0F, 0x10, 0x00, true, true, false, false},
		{"ZeroMinusZero", true, 0x00, 0x00, 0x00, true, true, false, false},
		{"BorrowOut", true, 0x20, 0x10, 0xF0, false, false, true, false},
		{"ZeroMinusOne", true, 0x01, 0x00, 0xFF, false, false, true, false},
		{"ZeroMinusZeroWithBorrow", false, 0x00, 0x00, 0xFF, false, false, true, false},
		{"NegMinusPosOverflow", true, 0x01, 0x80, 0x7F, true, false, false, true},
		{"BorrowInCausesOverflow", false, 0x00, 0x80, 0x7F, true, false, false, true},
		{"PosMinusNegOverflow", true, 0xFF, 0x7F, 0x80, false, false, true, true},
		{"PosMinusNegOverflow2", true, 0xB0, 0x50, 0xA0, false, false, true, true},
		{"NegMinusNegNoOverflow", true, 0xF0, 0xD0, 0xE0, false, false, true, false},
		{"NegMinusNegPositiveResult", true, 0xD0, 0xF0, 0x20, true, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xF1 // SBC Indirect Y
			bus.RAM[0x0001] = 0x10
			bus.RAM[0x0010] = 0xFF
			bus.RAM[0x0011] = 0x52
			bus.RAM[0x5300] = tc.valMem

			cpu.Reset()
			cpu.Y = 0x01
			cpu.A = tc.valReg
			cpu.SetFlag(CPU6502.FlagC, tc.carryIn)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, !tc.wantV)
			statusBefore := cpu.Status

			// when:
			for range 14 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.wantA {
				t.Errorf("A = 0x%02X, want 0x%02X", cpu.A, tc.wantA)
			}
			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}
			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}
			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}
			if got := cpu.Status&CPU6502.FlagV != 0; got != tc.wantV {
				t.Errorf("V flag = %v, want %v", got, tc.wantV)
			}

			const unaffectedMask = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB
			if statusBefore&unaffectedMask != cpu.Status&unaffectedMask {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// CMP Immediate
func TestCMPImmediateCanCompare(t *testing.T) {
	tests := []struct {
		name         string
		reg, mem     byte
		wantC, wantZ bool
		wantN        bool
	}{
		{"Greater", 0x30, 0x20, true, false, false},
		{"Equal", 0x20, 0x20, true, true, false},
		{"ZeroEqualZero", 0x00, 0x00, true, true, false},
		{"ZeroLessThanOne", 0x00, 0x01, false, false, true},
		{"HighBitGreaterIsUnsigned", 0x80, 0x01, true, false, false},
		{"HighBitLess", 0x01, 0x80, false, false, true},
		{"FFvsZero", 0xFF, 0x00, true, false, true},
		{"GreaterWithNegativeDiff", 0xFF, 0x7F, true, false, true},
		{"LessButNSet", 0x7F, 0xFF, false, false, true},
		{"LessButNClear", 0x10, 0xA0, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xC9 // CMP Immediate
			bus.RAM[0x0001] = tc.mem

			cpu.Reset()
			cpu.A = tc.reg
			cpu.SetFlag(CPU6502.FlagC, !tc.wantC)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, true)
			statusBefore := cpu.Status

			// when:
			for range 10 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.reg {
				t.Errorf("A = 0x%02X, want unchanged 0x%02X", cpu.A, tc.reg)
			}

			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}

			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}

			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}

			const unaffected = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB | CPU6502.FlagV
			if statusBefore&unaffected != cpu.Status&unaffected {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// CMP Zero Page
func TestCMPZeroPageCanCompare(t *testing.T) {
	tests := []struct {
		name         string
		reg, mem     byte
		wantC, wantZ bool
		wantN        bool
	}{
		{"Greater", 0x30, 0x20, true, false, false},
		{"Equal", 0x20, 0x20, true, true, false},
		{"ZeroEqualZero", 0x00, 0x00, true, true, false},
		{"ZeroLessThanOne", 0x00, 0x01, false, false, true},
		{"HighBitGreaterIsUnsigned", 0x80, 0x01, true, false, false},
		{"HighBitLess", 0x01, 0x80, false, false, true},
		{"FFvsZero", 0xFF, 0x00, true, false, true},
		{"GreaterWithNegativeDiff", 0xFF, 0x7F, true, false, true},
		{"LessButNSet", 0x7F, 0xFF, false, false, true},
		{"LessButNClear", 0x10, 0xA0, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xC5 // CMP Zero Page
			bus.RAM[0x0001] = 0x10
			bus.RAM[0x0010] = tc.mem

			cpu.Reset()
			cpu.A = tc.reg
			cpu.SetFlag(CPU6502.FlagC, !tc.wantC)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, true)
			statusBefore := cpu.Status

			// when:
			for range 11 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.reg {
				t.Errorf("A = 0x%02X, want unchanged 0x%02X", cpu.A, tc.reg)
			}

			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}

			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}

			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}

			const unaffected = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB | CPU6502.FlagV
			if statusBefore&unaffected != cpu.Status&unaffected {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// CMP Zero Page X
func TestCMPZeroPageXCanCompare(t *testing.T) {
	tests := []struct {
		name         string
		reg, mem     byte
		wantC, wantZ bool
		wantN        bool
	}{
		{"Greater", 0x30, 0x20, true, false, false},
		{"Equal", 0x20, 0x20, true, true, false},
		{"ZeroEqualZero", 0x00, 0x00, true, true, false},
		{"ZeroLessThanOne", 0x00, 0x01, false, false, true},
		{"HighBitGreaterIsUnsigned", 0x80, 0x01, true, false, false},
		{"HighBitLess", 0x01, 0x80, false, false, true},
		{"FFvsZero", 0xFF, 0x00, true, false, true},
		{"GreaterWithNegativeDiff", 0xFF, 0x7F, true, false, true},
		{"LessButNSet", 0x7F, 0xFF, false, false, true},
		{"LessButNClear", 0x10, 0xA0, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xD5 // CMP Zero Page X
			bus.RAM[0x0001] = 0x10
			bus.RAM[0x0014] = tc.mem

			cpu.Reset()
			cpu.A = tc.reg
			cpu.X = 0x04
			cpu.SetFlag(CPU6502.FlagC, !tc.wantC)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, true)
			statusBefore := cpu.Status

			// when:
			for range 12 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.reg {
				t.Errorf("A = 0x%02X, want unchanged 0x%02X", cpu.A, tc.reg)
			}

			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}

			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}

			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}

			const unaffected = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB | CPU6502.FlagV
			if statusBefore&unaffected != cpu.Status&unaffected {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// CMP Absolute
func TestCMPAbsoluteCanCompare(t *testing.T) {
	tests := []struct {
		name         string
		reg, mem     byte
		wantC, wantZ bool
		wantN        bool
	}{
		{"Greater", 0x30, 0x20, true, false, false},
		{"Equal", 0x20, 0x20, true, true, false},
		{"ZeroEqualZero", 0x00, 0x00, true, true, false},
		{"ZeroLessThanOne", 0x00, 0x01, false, false, true},
		{"HighBitGreaterIsUnsigned", 0x80, 0x01, true, false, false},
		{"HighBitLess", 0x01, 0x80, false, false, true},
		{"FFvsZero", 0xFF, 0x00, true, false, true},
		{"GreaterWithNegativeDiff", 0xFF, 0x7F, true, false, true},
		{"LessButNSet", 0x7F, 0xFF, false, false, true},
		{"LessButNClear", 0x10, 0xA0, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xCD // CMP Absolute
			bus.RAM[0x0001] = 0xF0
			bus.RAM[0x0002] = 0x52
			bus.RAM[0x52F0] = tc.mem

			cpu.Reset()
			cpu.A = tc.reg
			cpu.SetFlag(CPU6502.FlagC, !tc.wantC)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, true)
			statusBefore := cpu.Status

			// when:
			for range 12 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.reg {
				t.Errorf("A = 0x%02X, want unchanged 0x%02X", cpu.A, tc.reg)
			}

			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}

			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}

			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}

			const unaffected = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB | CPU6502.FlagV
			if statusBefore&unaffected != cpu.Status&unaffected {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// CMP Absolute X
func TestCMPAbsoluteXCanCompare(t *testing.T) {
	tests := []struct {
		name         string
		reg, mem     byte
		wantC, wantZ bool
		wantN        bool
	}{
		{"Greater", 0x30, 0x20, true, false, false},
		{"Equal", 0x20, 0x20, true, true, false},
		{"ZeroEqualZero", 0x00, 0x00, true, true, false},
		{"ZeroLessThanOne", 0x00, 0x01, false, false, true},
		{"HighBitGreaterIsUnsigned", 0x80, 0x01, true, false, false},
		{"HighBitLess", 0x01, 0x80, false, false, true},
		{"FFvsZero", 0xFF, 0x00, true, false, true},
		{"GreaterWithNegativeDiff", 0xFF, 0x7F, true, false, true},
		{"LessButNSet", 0x7F, 0xFF, false, false, true},
		{"LessButNClear", 0x10, 0xA0, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xDD // CMP Absolute X
			bus.RAM[0x0001] = 0xF0
			bus.RAM[0x0002] = 0x52
			bus.RAM[0x52FC] = tc.mem

			cpu.Reset()
			cpu.X = 0x0C
			cpu.A = tc.reg
			cpu.SetFlag(CPU6502.FlagC, !tc.wantC)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, true)
			statusBefore := cpu.Status

			// when:
			for range 12 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.reg {
				t.Errorf("A = 0x%02X, want unchanged 0x%02X", cpu.A, tc.reg)
			}

			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}

			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}

			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}

			const unaffected = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB | CPU6502.FlagV
			if statusBefore&unaffected != cpu.Status&unaffected {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

func TestCMPAbsoluteXPageCrossCanCompare(t *testing.T) {
	tests := []struct {
		name         string
		reg, mem     byte
		wantC, wantZ bool
		wantN        bool
	}{
		{"Greater", 0x30, 0x20, true, false, false},
		{"Equal", 0x20, 0x20, true, true, false},
		{"ZeroEqualZero", 0x00, 0x00, true, true, false},
		{"ZeroLessThanOne", 0x00, 0x01, false, false, true},
		{"HighBitGreaterIsUnsigned", 0x80, 0x01, true, false, false},
		{"HighBitLess", 0x01, 0x80, false, false, true},
		{"FFvsZero", 0xFF, 0x00, true, false, true},
		{"GreaterWithNegativeDiff", 0xFF, 0x7F, true, false, true},
		{"LessButNSet", 0x7F, 0xFF, false, false, true},
		{"LessButNClear", 0x10, 0xA0, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xDD // CMP Absolute X
			bus.RAM[0x0001] = 0xFF
			bus.RAM[0x0002] = 0x52
			bus.RAM[0x5300] = tc.mem

			cpu.Reset()
			cpu.X = 0x01
			cpu.A = tc.reg
			cpu.SetFlag(CPU6502.FlagC, !tc.wantC)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, true)
			statusBefore := cpu.Status

			// when:
			for range 13 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.reg {
				t.Errorf("A = 0x%02X, want unchanged 0x%02X", cpu.A, tc.reg)
			}

			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}

			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}

			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}

			const unaffected = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB | CPU6502.FlagV
			if statusBefore&unaffected != cpu.Status&unaffected {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// CMP Absolute Y
func TestCMPAbsoluteYCanCompare(t *testing.T) {
	tests := []struct {
		name         string
		reg, mem     byte
		wantC, wantZ bool
		wantN        bool
	}{
		{"Greater", 0x30, 0x20, true, false, false},
		{"Equal", 0x20, 0x20, true, true, false},
		{"ZeroEqualZero", 0x00, 0x00, true, true, false},
		{"ZeroLessThanOne", 0x00, 0x01, false, false, true},
		{"HighBitGreaterIsUnsigned", 0x80, 0x01, true, false, false},
		{"HighBitLess", 0x01, 0x80, false, false, true},
		{"FFvsZero", 0xFF, 0x00, true, false, true},
		{"GreaterWithNegativeDiff", 0xFF, 0x7F, true, false, true},
		{"LessButNSet", 0x7F, 0xFF, false, false, true},
		{"LessButNClear", 0x10, 0xA0, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xD9 // CMP Absolute Y
			bus.RAM[0x0001] = 0xF0
			bus.RAM[0x0002] = 0x52
			bus.RAM[0x52FC] = tc.mem

			cpu.Reset()
			cpu.Y = 0x0C
			cpu.A = tc.reg
			cpu.SetFlag(CPU6502.FlagC, !tc.wantC)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, true)
			statusBefore := cpu.Status

			// when:
			for range 12 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.reg {
				t.Errorf("A = 0x%02X, want unchanged 0x%02X", cpu.A, tc.reg)
			}

			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}

			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}

			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}

			const unaffected = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB | CPU6502.FlagV
			if statusBefore&unaffected != cpu.Status&unaffected {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

func TestCMPAbsoluteYPageCrossCanCompare(t *testing.T) {
	tests := []struct {
		name         string
		reg, mem     byte
		wantC, wantZ bool
		wantN        bool
	}{
		{"Greater", 0x30, 0x20, true, false, false},
		{"Equal", 0x20, 0x20, true, true, false},
		{"ZeroEqualZero", 0x00, 0x00, true, true, false},
		{"ZeroLessThanOne", 0x00, 0x01, false, false, true},
		{"HighBitGreaterIsUnsigned", 0x80, 0x01, true, false, false},
		{"HighBitLess", 0x01, 0x80, false, false, true},
		{"FFvsZero", 0xFF, 0x00, true, false, true},
		{"GreaterWithNegativeDiff", 0xFF, 0x7F, true, false, true},
		{"LessButNSet", 0x7F, 0xFF, false, false, true},
		{"LessButNClear", 0x10, 0xA0, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xD9 // CMP Absolute Y
			bus.RAM[0x0001] = 0xFF
			bus.RAM[0x0002] = 0x52
			bus.RAM[0x5300] = tc.mem

			cpu.Reset()
			cpu.Y = 0x01
			cpu.A = tc.reg
			cpu.SetFlag(CPU6502.FlagC, !tc.wantC)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, true)
			statusBefore := cpu.Status

			// when:
			for range 13 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.reg {
				t.Errorf("A = 0x%02X, want unchanged 0x%02X", cpu.A, tc.reg)
			}

			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}

			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}

			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}

			const unaffected = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB | CPU6502.FlagV
			if statusBefore&unaffected != cpu.Status&unaffected {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// CMP Indirect X
func TestCMPIndirectXCanCompare(t *testing.T) {
	tests := []struct {
		name         string
		reg, mem     byte
		wantC, wantZ bool
		wantN        bool
	}{
		{"Greater", 0x30, 0x20, true, false, false},
		{"Equal", 0x20, 0x20, true, true, false},
		{"ZeroEqualZero", 0x00, 0x00, true, true, false},
		{"ZeroLessThanOne", 0x00, 0x01, false, false, true},
		{"HighBitGreaterIsUnsigned", 0x80, 0x01, true, false, false},
		{"HighBitLess", 0x01, 0x80, false, false, true},
		{"FFvsZero", 0xFF, 0x00, true, false, true},
		{"GreaterWithNegativeDiff", 0xFF, 0x7F, true, false, true},
		{"LessButNSet", 0x7F, 0xFF, false, false, true},
		{"LessButNClear", 0x10, 0xA0, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xC1 // CMP Indirect X
			bus.RAM[0x0001] = 0x02
			bus.RAM[0x0006] = 0xF0
			bus.RAM[0x0007] = 0x52
			bus.RAM[0x52F0] = tc.mem

			cpu.Reset()
			cpu.X = 0x04
			cpu.A = tc.reg
			cpu.SetFlag(CPU6502.FlagC, !tc.wantC)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, true)
			statusBefore := cpu.Status

			// when:
			for range 14 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.reg {
				t.Errorf("A = 0x%02X, want unchanged 0x%02X", cpu.A, tc.reg)
			}

			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}

			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}

			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}

			const unaffected = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB | CPU6502.FlagV
			if statusBefore&unaffected != cpu.Status&unaffected {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// CMP Indirect Y
func TestCMPIndirectYCanCompare(t *testing.T) {
	tests := []struct {
		name         string
		reg, mem     byte
		wantC, wantZ bool
		wantN        bool
	}{
		{"Greater", 0x30, 0x20, true, false, false},
		{"Equal", 0x20, 0x20, true, true, false},
		{"ZeroEqualZero", 0x00, 0x00, true, true, false},
		{"ZeroLessThanOne", 0x00, 0x01, false, false, true},
		{"HighBitGreaterIsUnsigned", 0x80, 0x01, true, false, false},
		{"HighBitLess", 0x01, 0x80, false, false, true},
		{"FFvsZero", 0xFF, 0x00, true, false, true},
		{"GreaterWithNegativeDiff", 0xFF, 0x7F, true, false, true},
		{"LessButNSet", 0x7F, 0xFF, false, false, true},
		{"LessButNClear", 0x10, 0xA0, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xD1 // CMP Indirect Y
			bus.RAM[0x0001] = 0x10
			bus.RAM[0x0010] = 0xF0
			bus.RAM[0x0011] = 0x52
			bus.RAM[0x52F4] = tc.mem

			cpu.Reset()
			cpu.Y = 0x04
			cpu.A = tc.reg
			cpu.SetFlag(CPU6502.FlagC, !tc.wantC)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, true)
			statusBefore := cpu.Status

			// when:
			for range 13 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.reg {
				t.Errorf("A = 0x%02X, want unchanged 0x%02X", cpu.A, tc.reg)
			}

			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}

			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}

			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}

			const unaffected = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB | CPU6502.FlagV
			if statusBefore&unaffected != cpu.Status&unaffected {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

func TestCMPIndirectYPageBoundaryCanCompare(t *testing.T) {
	tests := []struct {
		name         string
		reg, mem     byte
		wantC, wantZ bool
		wantN        bool
	}{
		{"Greater", 0x30, 0x20, true, false, false},
		{"Equal", 0x20, 0x20, true, true, false},
		{"ZeroEqualZero", 0x00, 0x00, true, true, false},
		{"ZeroLessThanOne", 0x00, 0x01, false, false, true},
		{"HighBitGreaterIsUnsigned", 0x80, 0x01, true, false, false},
		{"HighBitLess", 0x01, 0x80, false, false, true},
		{"FFvsZero", 0xFF, 0x00, true, false, true},
		{"GreaterWithNegativeDiff", 0xFF, 0x7F, true, false, true},
		{"LessButNSet", 0x7F, 0xFF, false, false, true},
		{"LessButNClear", 0x10, 0xA0, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xD1 // CMP Indirect Y
			bus.RAM[0x0001] = 0x10
			bus.RAM[0x0010] = 0xFF
			bus.RAM[0x0011] = 0x52
			bus.RAM[0x5300] = tc.mem

			cpu.Reset()
			cpu.Y = 0x01
			cpu.A = tc.reg
			cpu.SetFlag(CPU6502.FlagC, !tc.wantC)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, true)
			statusBefore := cpu.Status

			// when:
			for range 14 {
				cpu.Clock()
			}

			// then:
			if cpu.A != tc.reg {
				t.Errorf("A = 0x%02X, want unchanged 0x%02X", cpu.A, tc.reg)
			}

			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}

			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}

			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}

			const unaffected = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB | CPU6502.FlagV
			if statusBefore&unaffected != cpu.Status&unaffected {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// CPX Immediate
func TestCPXImmediateCanCompare(t *testing.T) {
	tests := []struct {
		name         string
		reg, mem     byte
		wantC, wantZ bool
		wantN        bool
	}{
		{"Greater", 0x30, 0x20, true, false, false},
		{"Equal", 0x20, 0x20, true, true, false},
		{"ZeroEqualZero", 0x00, 0x00, true, true, false},
		{"ZeroLessThanOne", 0x00, 0x01, false, false, true},
		{"HighBitGreaterIsUnsigned", 0x80, 0x01, true, false, false},
		{"HighBitLess", 0x01, 0x80, false, false, true},
		{"FFvsZero", 0xFF, 0x00, true, false, true},
		{"GreaterWithNegativeDiff", 0xFF, 0x7F, true, false, true},
		{"LessButNSet", 0x7F, 0xFF, false, false, true},
		{"LessButNClear", 0x10, 0xA0, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xE0 // CPX Immediate
			bus.RAM[0x0001] = tc.mem

			cpu.Reset()
			cpu.X = tc.reg
			cpu.SetFlag(CPU6502.FlagC, !tc.wantC)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, true)
			statusBefore := cpu.Status

			// when:
			for range 10 {
				cpu.Clock()
			}

			// then:
			if cpu.X != tc.reg {
				t.Errorf("A = 0x%02X, want unchanged 0x%02X", cpu.A, tc.reg)
			}

			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}

			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}

			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}

			const unaffected = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB | CPU6502.FlagV
			if statusBefore&unaffected != cpu.Status&unaffected {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// CPX Zero Page
func TestCPXZeroPageCanCompare(t *testing.T) {
	tests := []struct {
		name         string
		reg, mem     byte
		wantC, wantZ bool
		wantN        bool
	}{
		{"Greater", 0x30, 0x20, true, false, false},
		{"Equal", 0x20, 0x20, true, true, false},
		{"ZeroEqualZero", 0x00, 0x00, true, true, false},
		{"ZeroLessThanOne", 0x00, 0x01, false, false, true},
		{"HighBitGreaterIsUnsigned", 0x80, 0x01, true, false, false},
		{"HighBitLess", 0x01, 0x80, false, false, true},
		{"FFvsZero", 0xFF, 0x00, true, false, true},
		{"GreaterWithNegativeDiff", 0xFF, 0x7F, true, false, true},
		{"LessButNSet", 0x7F, 0xFF, false, false, true},
		{"LessButNClear", 0x10, 0xA0, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xE4 // CPX Zero Page
			bus.RAM[0x0001] = 0x10
			bus.RAM[0x0010] = tc.mem

			cpu.Reset()
			cpu.X = tc.reg
			cpu.SetFlag(CPU6502.FlagC, !tc.wantC)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, true)
			statusBefore := cpu.Status

			// when:
			for range 11 {
				cpu.Clock()
			}

			// then:
			if cpu.X != tc.reg {
				t.Errorf("A = 0x%02X, want unchanged 0x%02X", cpu.A, tc.reg)
			}

			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}

			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}

			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}

			const unaffected = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB | CPU6502.FlagV
			if statusBefore&unaffected != cpu.Status&unaffected {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// CPX Absolute
func TestCPXAbsoluteCanCompare(t *testing.T) {
	tests := []struct {
		name         string
		reg, mem     byte
		wantC, wantZ bool
		wantN        bool
	}{
		{"Greater", 0x30, 0x20, true, false, false},
		{"Equal", 0x20, 0x20, true, true, false},
		{"ZeroEqualZero", 0x00, 0x00, true, true, false},
		{"ZeroLessThanOne", 0x00, 0x01, false, false, true},
		{"HighBitGreaterIsUnsigned", 0x80, 0x01, true, false, false},
		{"HighBitLess", 0x01, 0x80, false, false, true},
		{"FFvsZero", 0xFF, 0x00, true, false, true},
		{"GreaterWithNegativeDiff", 0xFF, 0x7F, true, false, true},
		{"LessButNSet", 0x7F, 0xFF, false, false, true},
		{"LessButNClear", 0x10, 0xA0, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xEC // CPX Absolute
			bus.RAM[0x0001] = 0xF0
			bus.RAM[0x0002] = 0x52
			bus.RAM[0x52F0] = tc.mem

			cpu.Reset()
			cpu.X = tc.reg
			cpu.SetFlag(CPU6502.FlagC, !tc.wantC)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, true)
			statusBefore := cpu.Status

			// when:
			for range 12 {
				cpu.Clock()
			}

			// then:
			if cpu.X != tc.reg {
				t.Errorf("A = 0x%02X, want unchanged 0x%02X", cpu.A, tc.reg)
			}

			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}

			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}

			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}

			const unaffected = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB | CPU6502.FlagV
			if statusBefore&unaffected != cpu.Status&unaffected {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// CPY Immediate
func TestCPYImmediateCanCompare(t *testing.T) {
	tests := []struct {
		name         string
		reg, mem     byte
		wantC, wantZ bool
		wantN        bool
	}{
		{"Greater", 0x30, 0x20, true, false, false},
		{"Equal", 0x20, 0x20, true, true, false},
		{"ZeroEqualZero", 0x00, 0x00, true, true, false},
		{"ZeroLessThanOne", 0x00, 0x01, false, false, true},
		{"HighBitGreaterIsUnsigned", 0x80, 0x01, true, false, false},
		{"HighBitLess", 0x01, 0x80, false, false, true},
		{"FFvsZero", 0xFF, 0x00, true, false, true},
		{"GreaterWithNegativeDiff", 0xFF, 0x7F, true, false, true},
		{"LessButNSet", 0x7F, 0xFF, false, false, true},
		{"LessButNClear", 0x10, 0xA0, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xC0 // CPY Immediate
			bus.RAM[0x0001] = tc.mem

			cpu.Reset()
			cpu.Y = tc.reg
			cpu.SetFlag(CPU6502.FlagC, !tc.wantC)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, true)
			statusBefore := cpu.Status

			// when:
			for range 10 {
				cpu.Clock()
			}

			// then:
			if cpu.Y != tc.reg {
				t.Errorf("A = 0x%02X, want unchanged 0x%02X", cpu.A, tc.reg)
			}

			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}

			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}

			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}

			const unaffected = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB | CPU6502.FlagV
			if statusBefore&unaffected != cpu.Status&unaffected {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// CPY Zero Page
func TestCPYZeroPageCanCompare(t *testing.T) {
	tests := []struct {
		name         string
		reg, mem     byte
		wantC, wantZ bool
		wantN        bool
	}{
		{"Greater", 0x30, 0x20, true, false, false},
		{"Equal", 0x20, 0x20, true, true, false},
		{"ZeroEqualZero", 0x00, 0x00, true, true, false},
		{"ZeroLessThanOne", 0x00, 0x01, false, false, true},
		{"HighBitGreaterIsUnsigned", 0x80, 0x01, true, false, false},
		{"HighBitLess", 0x01, 0x80, false, false, true},
		{"FFvsZero", 0xFF, 0x00, true, false, true},
		{"GreaterWithNegativeDiff", 0xFF, 0x7F, true, false, true},
		{"LessButNSet", 0x7F, 0xFF, false, false, true},
		{"LessButNClear", 0x10, 0xA0, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xC4 // CPY Zero Page
			bus.RAM[0x0001] = 0x10
			bus.RAM[0x0010] = tc.mem

			cpu.Reset()
			cpu.Y = tc.reg
			cpu.SetFlag(CPU6502.FlagC, !tc.wantC)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, true)
			statusBefore := cpu.Status

			// when:
			for range 11 {
				cpu.Clock()
			}

			// then:
			if cpu.Y != tc.reg {
				t.Errorf("A = 0x%02X, want unchanged 0x%02X", cpu.A, tc.reg)
			}

			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}

			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}

			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}

			const unaffected = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB | CPU6502.FlagV
			if statusBefore&unaffected != cpu.Status&unaffected {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}

// CPY Absolute
func TestCPYAbsoluteCanCompare(t *testing.T) {
	tests := []struct {
		name         string
		reg, mem     byte
		wantC, wantZ bool
		wantN        bool
	}{
		{"Greater", 0x30, 0x20, true, false, false},
		{"Equal", 0x20, 0x20, true, true, false},
		{"ZeroEqualZero", 0x00, 0x00, true, true, false},
		{"ZeroLessThanOne", 0x00, 0x01, false, false, true},
		{"HighBitGreaterIsUnsigned", 0x80, 0x01, true, false, false},
		{"HighBitLess", 0x01, 0x80, false, false, true},
		{"FFvsZero", 0xFF, 0x00, true, false, true},
		{"GreaterWithNegativeDiff", 0xFF, 0x7F, true, false, true},
		{"LessButNSet", 0x7F, 0xFF, false, false, true},
		{"LessButNClear", 0x10, 0xA0, false, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given:
			bus := Bus.NewBus()
			cpu := &CPU6502.CPU{}
			cpu.ConnectBus(bus)

			bus.RAM[0xFFFC] = 0x00
			bus.RAM[0xFFFD] = 0x00
			bus.RAM[0x0000] = 0xCC // CPY Absolute
			bus.RAM[0x0001] = 0xFF
			bus.RAM[0x0002] = 0x52
			bus.RAM[0x52FF] = tc.mem

			cpu.Reset()
			cpu.Y = tc.reg
			cpu.SetFlag(CPU6502.FlagC, !tc.wantC)
			cpu.SetFlag(CPU6502.FlagZ, !tc.wantZ)
			cpu.SetFlag(CPU6502.FlagN, !tc.wantN)
			cpu.SetFlag(CPU6502.FlagV, true)
			statusBefore := cpu.Status

			// when:
			for range 11 {
				cpu.Clock()
			}

			// then:
			if cpu.Y != tc.reg {
				t.Errorf("A = 0x%02X, want unchanged 0x%02X", cpu.A, tc.reg)
			}

			if got := cpu.Status&CPU6502.FlagC != 0; got != tc.wantC {
				t.Errorf("C flag = %v, want %v", got, tc.wantC)
			}

			if got := cpu.Status&CPU6502.FlagZ != 0; got != tc.wantZ {
				t.Errorf("Z flag = %v, want %v", got, tc.wantZ)
			}

			if got := cpu.Status&CPU6502.FlagN != 0; got != tc.wantN {
				t.Errorf("N flag = %v, want %v", got, tc.wantN)
			}

			const unaffected = CPU6502.FlagI | CPU6502.FlagD | CPU6502.FlagB | CPU6502.FlagV
			if statusBefore&unaffected != cpu.Status&unaffected {
				t.Errorf("unaffected flags changed: before=%08b after=%08b", statusBefore, cpu.Status)
			}
		})
	}
}
