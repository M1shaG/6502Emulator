package tests

import (
	CPU6502 "nesem/6502"
	Bus "nesem/bus"
	"os"
	"testing"
)

type step struct {
	pc             Bus.Word
	op             byte
	a, x, y, sp, p byte
}

func TestKlausFunctional(t *testing.T) {
	data, err := os.ReadFile("6502_functional_test.bin")
	if err != nil {
		t.Skip("test binary not found")
	}

	bus := Bus.NewBus()
	cpu := &CPU6502.CPU{}
	cpu.ConnectBus(bus)
	copy(bus.RAM[:], data)

	bus.RAM[0xFFFC] = 0x00
	bus.RAM[0xFFFD] = 0x04
	cpu.Reset()

	for range 8 {
		cpu.Clock()
	}

	const success = 0x336D

	var trace [32]step
	n := 0

	passed := false

	for range 100_000_000 {
		pc := cpu.PC
		if pc == success {
			passed = true
			break
		}
		trace[n%32] = step{pc, bus.RAM[pc], cpu.A, cpu.X, cpu.Y, cpu.SP, cpu.Status}
		n++

		cpu.Step()

		if cpu.PC == pc {
			break
		}
	}

	if !passed {
		start := 0
		if n > 32 {
			start = n - 32
		}
		for k := start; k < n; k++ {
			s := trace[k%32]
			t.Logf("%04X op=%02X A=%02X X=%02X Y=%02X SP=%02X P=%08b",
				s.pc, s.op, s.a, s.x, s.y, s.sp, s.p)
		}
		t.Fatalf("trapped at PC=0x%04X A=%02X X=%02X Y=%02X SP=%02X P=%08b",
			cpu.PC, cpu.A, cpu.X, cpu.Y, cpu.SP, cpu.Status)
	}
}
