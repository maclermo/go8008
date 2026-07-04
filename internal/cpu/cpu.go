package cpu

import (
	"fmt"
	"strings"
)

type InstructionSet map[byte]Instruction

type Memory [16 * 1024]byte

type Stack [7]uint16

type CPU struct {
	PC uint16
	SP int

	// Flags
	SF bool
	ZF bool
	PF bool
	CF bool

	// Registers
	AR uint8 // 000
	BR uint8 // 001
	CR uint8 // 010
	DR uint8 // 011
	ER uint8 // 100
	HR uint8 // 101
	LR uint8 // 110
	MR uint8 // 111

	Stack        Stack
	Memory       Memory
	Instructions InstructionSet
}

type Instruction struct {
	Cycles   int
	Mnemonic string
	Execute  func(*CPU) bool
}

func New(program []byte) *CPU {
	cpu := &CPU{
		Instructions: InstructionSet{
			0x00: Instruction{
				Mnemonic: "HLT",
				Execute:  func(c *CPU) bool { return hlt() },
			},
			0x01: Instruction{
				Mnemonic: "HLT",
				Execute:  func(c *CPU) bool { return hlt() },
			},
			0x02: Instruction{
				Mnemonic: "RLC",
				Execute:  func(c *CPU) bool { return rlc(c) },
			},
			0x03: Instruction{
				Mnemonic: "RFC",
				Execute:  func(c *CPU) bool { return retIf(c, !c.CF) },
			},
			0x04: Instruction{
				Mnemonic: "ADI d8",
				Execute:  func(c *CPU) bool { return add(c) },
			},
			0x05: Instruction{
				Mnemonic: "RST 0",
				Execute:  func(c *CPU) bool { return rst(c, 0) },
			},
			0x06: Instruction{
				Mnemonic: "LAI",
				Execute:  func(c *CPU) bool { return load(c, &c.AR) },
			},
			0x07: Instruction{
				Mnemonic: "RET",
				Execute:  func(c *CPU) bool { return ret(c) },
			},
			0x08: Instruction{
				Mnemonic: "INB",
				Execute:  func(c *CPU) bool { return inc(c, &c.BR) },
			},
			0x09: Instruction{
				Mnemonic: "DCB",
				Execute:  func(c *CPU) bool { return dec(c, &c.BR) },
			},
			0x0A: Instruction{
				Mnemonic: "RRC",
				Execute:  func(c *CPU) bool { return rrc(c) },
			},
			0x0B: Instruction{
				Mnemonic: "RFZ",
				Execute:  func(c *CPU) bool { return retIf(c, !c.ZF) },
			},
			0x0C: Instruction{
				Mnemonic: "ACI d8",
				Execute:  func(c *CPU) bool { return aci(c) },
			},
			0x0D: Instruction{
				Mnemonic: "RST 1",
				Execute:  func(c *CPU) bool { return rst(c, 1) },
			},
			0x0E: Instruction{
				Mnemonic: "LBI d8",
				Execute:  func(c *CPU) bool { return load(c, &c.BR) },
			},
			0x0F: Instruction{
				Mnemonic: "RET",
				Execute:  func(c *CPU) bool { return ret(c) },
			},
			0x10: Instruction{
				Mnemonic: "INC",
				Execute:  func(c *CPU) bool { return inc(c, &c.CR) },
			},
			0x11: Instruction{
				Mnemonic: "DCC",
				Execute:  func(c *CPU) bool { return dec(c, &c.CR) },
			},
			0x12: Instruction{
				Mnemonic: "RAL",
				Execute:  func(c *CPU) bool { return ral(c) },
			},
			0x13: Instruction{
				Mnemonic: "RFS",
				Execute:  func(c *CPU) bool { return retIf(c, c.SF) },
			},
			0x14: Instruction{
				Mnemonic: "SUI d8",
				Execute:  func(c *CPU) bool { return sub(c) },
			},
			0x15: Instruction{
				Mnemonic: "RST 2",
				Execute:  func(c *CPU) bool { return rst(c, 2) },
			},
			0x16: Instruction{
				Mnemonic: "LCI d8",
				Execute:  func(c *CPU) bool { return load(c, &c.CR) },
			},
			0x17: Instruction{
				Mnemonic: "RET",
				Execute:  func(c *CPU) bool { return ret(c) },
			},
			0x18: Instruction{
				Mnemonic: "IND",
				Execute:  func(c *CPU) bool { return inc(c, &c.DR) },
			},
			0x19: Instruction{
				Mnemonic: "DCD",
				Execute:  func(c *CPU) bool { return dec(c, &c.DR) },
			},
			0x1A: Instruction{
				Mnemonic: "RAR",
				Execute:  func(c *CPU) bool { return rar(c) },
			},
			0x1B: Instruction{
				Mnemonic: "RFP",
				Execute:  func(c *CPU) bool { return retIf(c, !c.PF) },
			},
			0x1C: Instruction{
				Mnemonic: "SBI d8",
				Execute:  func(c *CPU) bool { return sbi(c) },
			},
			0x1D: Instruction{
				Mnemonic: "RST 3",
				Execute:  func(c *CPU) bool { return rst(c, 3) },
			},
			0x1E: Instruction{
				Mnemonic: "LDI d8",
				Execute:  func(c *CPU) bool { return load(c, &c.DR) },
			},
			0x1F: Instruction{
				Mnemonic: "RET",
				Execute:  func(c *CPU) bool { return ret(c) },
			},
			0x20: Instruction{
				Mnemonic: "INE",
				Execute:  func(c *CPU) bool { return inc(c, &c.ER) },
			},
			0x21: Instruction{
				Mnemonic: "DCE",
				Execute:  func(c *CPU) bool { return dec(c, &c.ER) },
			},
			0x23: Instruction{
				Mnemonic: "RTC",
				Execute:  func(c *CPU) bool { return retIf(c, c.CF) },
			},
			0x24: Instruction{
				Mnemonic: "NDI d8",
				Execute:  func(c *CPU) bool { return ndi(c) },
			},
			0x25: Instruction{
				Mnemonic: "RST 4",
				Execute:  func(c *CPU) bool { return rst(c, 4) },
			},
			0x26: Instruction{
				Mnemonic: "LEI d8",
				Execute:  func(c *CPU) bool { return load(c, &c.ER) },
			},
			0x27: Instruction{
				Mnemonic: "RET",
				Execute:  func(c *CPU) bool { return ret(c) },
			},
			0x28: Instruction{
				Mnemonic: "INH",
				Execute:  func(c *CPU) bool { return inc(c, &c.HR) },
			},
			0x29: Instruction{
				Mnemonic: "DCH",
				Execute:  func(c *CPU) bool { return dec(c, &c.HR) },
			},
			0x2B: Instruction{
				Mnemonic: "RTZ",
				Execute:  func(c *CPU) bool { return retIf(c, c.ZF) },
			},
			0x2C: Instruction{
				Mnemonic: "XRI d8",
				Execute:  func(c *CPU) bool { return xri(c) },
			},
			0x2D: Instruction{
				Mnemonic: "RST 5",
				Execute:  func(c *CPU) bool { return rst(c, 5) },
			},
			0x2E: Instruction{
				Mnemonic: "LHI d8",
				Execute:  func(c *CPU) bool { return load(c, &c.HR) },
			},
			0x2F: Instruction{
				Mnemonic: "RET",
				Execute:  func(c *CPU) bool { return ret(c) },
			},
			0x30: Instruction{
				Mnemonic: "INL",
				Execute:  func(c *CPU) bool { return inc(c, &c.LR) },
			},
			0x31: Instruction{
				Mnemonic: "DCL",
				Execute:  func(c *CPU) bool { return dec(c, &c.LR) },
			},
			0x33: Instruction{
				Mnemonic: "RTS",
				Execute:  func(c *CPU) bool { return retIf(c, !c.SF) },
			},
			0x34: Instruction{
				Mnemonic: "ORI d8",
				Execute:  func(c *CPU) bool { return ori(c) },
			},
			0x35: Instruction{
				Mnemonic: "RST 6",
				Execute:  func(c *CPU) bool { return rst(c, 6) },
			},
			0x36: Instruction{
				Mnemonic: "LLI d8",
				Execute:  func(c *CPU) bool { return load(c, &c.LR) },
			},
			0x37: Instruction{
				Mnemonic: "RET",
				Execute:  func(c *CPU) bool { return ret(c) },
			},
			0x3B: Instruction{
				Mnemonic: "RTP",
				Execute:  func(c *CPU) bool { return retIf(c, c.PF) },
			},
			0x3C: Instruction{
				Mnemonic: "CPI d8",
				Execute:  func(c *CPU) bool { return cpi(c) },
			},
			0x3D: Instruction{
				Mnemonic: "RST 7",
				Execute:  func(c *CPU) bool { return rst(c, 7) },
			},
			0x3E: Instruction{
				Mnemonic: "LMI d8",
				Execute:  func(c *CPU) bool { return load(c, &c.MR) },
			},
			0x3F: Instruction{
				Mnemonic: "RET",
				Execute:  func(c *CPU) bool { return ret(c) },
			},
			0x40: Instruction{
				Mnemonic: "JFC a16",
				Execute:  func(c *CPU) bool { return jmpIf(c, !c.CF) },
			},
			0x41: Instruction{
				Mnemonic: "INP 0",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x42: Instruction{
				Mnemonic: "CFC a16",
				Execute:  func(c *CPU) bool { return calIf(c, !c.CF) },
			},
			0x43: Instruction{
				Mnemonic: "INP 1",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x44: Instruction{
				Mnemonic: "JMP a16",
				Execute:  func(c *CPU) bool { return jmp(c) },
			},
			0x45: Instruction{
				Mnemonic: "INP 2",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x46: Instruction{
				Mnemonic: "CAL a16",
				Execute:  func(c *CPU) bool { return cal(c) },
			},
			0x47: Instruction{
				Mnemonic: "INP 3",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x48: Instruction{
				Mnemonic: "JFZ a16",
				Execute:  func(c *CPU) bool { return jmpIf(c, !c.ZF) },
			},
			0x49: Instruction{
				Mnemonic: "INP 4",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x4A: Instruction{
				Mnemonic: "CFZ a16",
				Execute:  func(c *CPU) bool { return calIf(c, !c.ZF) },
			},
			0x4B: Instruction{
				Mnemonic: "INP 5",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x4C: Instruction{
				Mnemonic: "JMP a16",
				Execute:  func(c *CPU) bool { return jmp(c) },
			},
			0x4D: Instruction{
				Mnemonic: "INP 6",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x4E: Instruction{
				Mnemonic: "CAL a16",
				Execute:  func(c *CPU) bool { return cal(c) },
			},
			0x4F: Instruction{
				Mnemonic: "INP 7",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x50: Instruction{
				Mnemonic: "JFS a16",
				Execute:  func(c *CPU) bool { return jmpIf(c, !c.SF) },
			},
			0x51: Instruction{
				Mnemonic: "OUT 8",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x52: Instruction{
				Mnemonic: "CFS a16",
				Execute:  func(c *CPU) bool { return calIf(c, !c.SF) },
			},
			0x53: Instruction{
				Mnemonic: "OUT 9",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x54: Instruction{
				Mnemonic: "JMP a16",
				Execute:  func(c *CPU) bool { return jmp(c) },
			},
			0x55: Instruction{
				Mnemonic: "OUT 10",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x56: Instruction{
				Mnemonic: "CAL a16",
				Execute:  func(c *CPU) bool { return cal(c) },
			},
			0x57: Instruction{
				Mnemonic: "OUT 11",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x58: Instruction{
				Mnemonic: "JFP a16",
				Execute:  func(c *CPU) bool { return jmpIf(c, !c.PF) },
			},
			0x59: Instruction{
				Mnemonic: "OUT 12",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x5A: Instruction{
				Mnemonic: "CFP a16",
				Execute:  func(c *CPU) bool { return calIf(c, !c.PF) },
			},
			0x5B: Instruction{
				Mnemonic: "OUT 13",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x5C: Instruction{
				Mnemonic: "JMP a16",
				Execute:  func(c *CPU) bool { return jmp(c) },
			},
			0x5D: Instruction{
				Mnemonic: "OUT 14",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x5E: Instruction{
				Mnemonic: "CAL a16",
				Execute:  func(c *CPU) bool { return cal(c) },
			},
			0x5F: Instruction{
				Mnemonic: "OUT 15",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x60: Instruction{
				Mnemonic: "JTC a16",
				Execute:  func(c *CPU) bool { return jmpIf(c, c.CF) },
			},
			0x61: Instruction{
				Mnemonic: "OUT 16",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x62: Instruction{
				Mnemonic: "CTC a16",
				Execute:  func(c *CPU) bool { return calIf(c, c.CF) },
			},
			0x63: Instruction{
				Mnemonic: "OUT 17",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x64: Instruction{
				Mnemonic: "JMP a16",
				Execute:  func(c *CPU) bool { return jmp(c) },
			},
			0x65: Instruction{
				Mnemonic: "OUT 18",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x66: Instruction{
				Mnemonic: "CAL a16",
				Execute:  func(c *CPU) bool { return cal(c) },
			},
			0x67: Instruction{
				Mnemonic: "OUT 19",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x68: Instruction{
				Mnemonic: "JTZ a16",
				Execute:  func(c *CPU) bool { return jmpIf(c, c.ZF) },
			},
			0x69: Instruction{
				Mnemonic: "OUT 20",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x6A: Instruction{
				Mnemonic: "CTZ a16",
				Execute:  func(c *CPU) bool { return calIf(c, c.ZF) },
			},
			0x6B: Instruction{
				Mnemonic: "OUT 21",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x6C: Instruction{
				Mnemonic: "JMP a16",
				Execute:  func(c *CPU) bool { return jmp(c) },
			},
			0x6D: Instruction{
				Mnemonic: "OUT 22",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x6E: Instruction{
				Mnemonic: "CAL a16",
				Execute:  func(c *CPU) bool { return cal(c) },
			},
			0x6F: Instruction{
				Mnemonic: "OUT 23",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x70: Instruction{
				Mnemonic: "JTS a16",
				Execute:  func(c *CPU) bool { return jmpIf(c, c.SF) },
			},
			0x71: Instruction{
				Mnemonic: "OUT 24",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x72: Instruction{
				Mnemonic: "CTS a16",
				Execute:  func(c *CPU) bool { return calIf(c, c.SF) },
			},
			0x73: Instruction{
				Mnemonic: "OUT 25",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x74: Instruction{
				Mnemonic: "JMP a16",
				Execute:  func(c *CPU) bool { return jmp(c) },
			},
			0x75: Instruction{
				Mnemonic: "OUT 26",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x76: Instruction{
				Mnemonic: "CAL a16",
				Execute:  func(c *CPU) bool { return cal(c) },
			},
			0x77: Instruction{
				Mnemonic: "OUT 27",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x78: Instruction{
				Mnemonic: "JTP a16",
				Execute:  func(c *CPU) bool { return jmpIf(c, c.PF) },
			},
			0x79: Instruction{
				Mnemonic: "OUT 28",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x7A: Instruction{
				Mnemonic: "CTP a16",
				Execute:  func(c *CPU) bool { return calIf(c, c.PF) },
			},
			0x7B: Instruction{
				Mnemonic: "OUT 29",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x7C: Instruction{
				Mnemonic: "JMP a16",
				Execute:  func(c *CPU) bool { return jmp(c) },
			},
			0x7D: Instruction{
				Mnemonic: "OUT 30",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x7E: Instruction{
				Mnemonic: "CAL a16",
				Execute:  func(c *CPU) bool { return cal(c) },
			},
			0x7F: Instruction{
				Mnemonic: "OUT 31",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x80: Instruction{
				Mnemonic: "ADA",
				Execute:  func(c *CPU) bool { return addFrom(c, &c.AR, false) },
			},
			0x81: Instruction{
				Mnemonic: "ADB",
				Execute:  func(c *CPU) bool { return addFrom(c, &c.BR, false) },
			},
			0x82: Instruction{
				Mnemonic: "ADC",
				Execute:  func(c *CPU) bool { return addFrom(c, &c.CR, false) },
			},
			0x83: Instruction{
				Mnemonic: "ADD",
				Execute:  func(c *CPU) bool { return addFrom(c, &c.DR, false) },
			},
			0x84: Instruction{
				Mnemonic: "ADE",
				Execute:  func(c *CPU) bool { return addFrom(c, &c.ER, false) },
			},
			0x85: Instruction{
				Mnemonic: "ADH",
				Execute:  func(c *CPU) bool { return addFrom(c, &c.HR, false) },
			},
			0x86: Instruction{
				Mnemonic: "ADL",
				Execute:  func(c *CPU) bool { return addFrom(c, &c.LR, false) },
			},
			0x87: Instruction{
				Mnemonic: "ADM",
				Execute:  func(c *CPU) bool { return addFrom(c, &c.MR, true) },
			},
			0x88: Instruction{
				Mnemonic: "ACA",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x89: Instruction{
				Mnemonic: "ACB",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x8A: Instruction{
				Mnemonic: "ACC",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x8B: Instruction{
				Mnemonic: "ACD",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x8C: Instruction{
				Mnemonic: "ACE",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x8D: Instruction{
				Mnemonic: "ACH",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x8E: Instruction{
				Mnemonic: "ACL",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x8F: Instruction{
				Mnemonic: "ACM",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x90: Instruction{
				Mnemonic: "SUA",
				Execute:  func(c *CPU) bool { return subFrom(c, &c.AR, false) },
			},
			0x91: Instruction{
				Mnemonic: "SUB",
				Execute:  func(c *CPU) bool { return subFrom(c, &c.BR, false) },
			},
			0x92: Instruction{
				Mnemonic: "SUC",
				Execute:  func(c *CPU) bool { return subFrom(c, &c.CR, false) },
			},
			0x93: Instruction{
				Mnemonic: "SUD",
				Execute:  func(c *CPU) bool { return subFrom(c, &c.DR, false) },
			},
			0x94: Instruction{
				Mnemonic: "SUE",
				Execute:  func(c *CPU) bool { return subFrom(c, &c.ER, false) },
			},
			0x95: Instruction{
				Mnemonic: "SUH",
				Execute:  func(c *CPU) bool { return subFrom(c, &c.HR, false) },
			},
			0x96: Instruction{
				Mnemonic: "SUL",
				Execute:  func(c *CPU) bool { return subFrom(c, &c.LR, false) },
			},
			0x97: Instruction{
				Mnemonic: "SUM",
				Execute:  func(c *CPU) bool { return subFrom(c, &c.MR, true) },
			},
			0x98: Instruction{
				Mnemonic: "SBA",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x99: Instruction{
				Mnemonic: "SBB",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x9A: Instruction{
				Mnemonic: "SBC",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x9B: Instruction{
				Mnemonic: "SBD",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x9C: Instruction{
				Mnemonic: "SBE",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x9D: Instruction{
				Mnemonic: "SBH",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x9E: Instruction{
				Mnemonic: "SBL",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0x9F: Instruction{
				Mnemonic: "SBM",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xA0: Instruction{
				Mnemonic: "NDA",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xA1: Instruction{
				Mnemonic: "NDB",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xA2: Instruction{
				Mnemonic: "NDC",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xA3: Instruction{
				Mnemonic: "NDD",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xA4: Instruction{
				Mnemonic: "NDE",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xA5: Instruction{
				Mnemonic: "NDH",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xA6: Instruction{
				Mnemonic: "NDL",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xA7: Instruction{
				Mnemonic: "NDM",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xA8: Instruction{
				Mnemonic: "XRA",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xA9: Instruction{
				Mnemonic: "XRB",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xAA: Instruction{
				Mnemonic: "XRC",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xAB: Instruction{
				Mnemonic: "XRD",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xAC: Instruction{
				Mnemonic: "XRE",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xAD: Instruction{
				Mnemonic: "XRH",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xAE: Instruction{
				Mnemonic: "XRL",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xAF: Instruction{
				Mnemonic: "XRM",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xB0: Instruction{
				Mnemonic: "ORA",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xB1: Instruction{
				Mnemonic: "ORB",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xB2: Instruction{
				Mnemonic: "ORC",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xB3: Instruction{
				Mnemonic: "ORD",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xB4: Instruction{
				Mnemonic: "ORE",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xB5: Instruction{
				Mnemonic: "ORH",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xB6: Instruction{
				Mnemonic: "ORL",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xB7: Instruction{
				Mnemonic: "ORM",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xB8: Instruction{
				Mnemonic: "CPA",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xB9: Instruction{
				Mnemonic: "CPB",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xBA: Instruction{
				Mnemonic: "CPC",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xBB: Instruction{
				Mnemonic: "CPD",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xBC: Instruction{
				Mnemonic: "CPE",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xBD: Instruction{
				Mnemonic: "CPH",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xBE: Instruction{
				Mnemonic: "CPL",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xBF: Instruction{
				Mnemonic: "CPM",
				Execute:  func(c *CPU) bool { return unimplemented(c) },
			},
			0xC0: Instruction{
				Mnemonic: "NOP",
				Execute:  func(c *CPU) bool { return nop() },
			},
			0xC1: Instruction{
				Mnemonic: "LAB",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.AR, false, &c.BR) },
			},
			0xC2: Instruction{
				Mnemonic: "LAC",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.AR, false, &c.CR) },
			},
			0xC3: Instruction{
				Mnemonic: "LAD",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.AR, false, &c.DR) },
			},
			0xC4: Instruction{
				Mnemonic: "LAE",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.AR, false, &c.ER) },
			},
			0xC5: Instruction{
				Mnemonic: "LAH",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.AR, false, &c.HR) },
			},
			0xC6: Instruction{
				Mnemonic: "LAL",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.AR, false, &c.LR) },
			},
			0xC7: Instruction{
				Mnemonic: "LAM",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.AR, true, &c.MR) },
			},
			0xC8: Instruction{
				Mnemonic: "LBA",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.BR, false, &c.AR) },
			},
			0xC9: Instruction{
				Mnemonic: "LBB",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.BR, false, &c.BR) },
			},
			0xCA: Instruction{
				Mnemonic: "LBC",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.BR, false, &c.CR) },
			},
			0xCB: Instruction{
				Mnemonic: "LBD",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.BR, false, &c.DR) },
			},
			0xCC: Instruction{
				Mnemonic: "LBE",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.BR, false, &c.ER) },
			},
			0xCD: Instruction{
				Mnemonic: "LBH",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.BR, false, &c.HR) },
			},
			0xCE: Instruction{
				Mnemonic: "LBL",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.BR, false, &c.LR) },
			},
			0xCF: Instruction{
				Mnemonic: "LBM",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.BR, true, &c.MR) },
			},
			0xD0: Instruction{
				Mnemonic: "LCA",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.CR, false, &c.AR) },
			},
			0xD1: Instruction{
				Mnemonic: "LCB",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.CR, false, &c.BR) },
			},
			0xD2: Instruction{
				Mnemonic: "LCC",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.CR, false, &c.CR) },
			},
			0xD3: Instruction{
				Mnemonic: "LCD",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.CR, false, &c.DR) },
			},
			0xD4: Instruction{
				Mnemonic: "LCE",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.CR, false, &c.ER) },
			},
			0xD5: Instruction{
				Mnemonic: "LCH",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.CR, false, &c.HR) },
			},
			0xD6: Instruction{
				Mnemonic: "LCL",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.CR, false, &c.LR) },
			},
			0xD7: Instruction{
				Mnemonic: "LCM",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.CR, true, &c.MR) },
			},
			0xD8: Instruction{
				Mnemonic: "LDA",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.DR, false, &c.AR) },
			},
			0xD9: Instruction{
				Mnemonic: "LDB",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.DR, false, &c.BR) },
			},
			0xDA: Instruction{
				Mnemonic: "LDC",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.DR, false, &c.CR) },
			},
			0xDB: Instruction{
				Mnemonic: "LDD",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.DR, false, &c.DR) },
			},
			0xDC: Instruction{
				Mnemonic: "LDE",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.DR, false, &c.ER) },
			},
			0xDD: Instruction{
				Mnemonic: "LDH",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.DR, false, &c.HR) },
			},
			0xDE: Instruction{
				Mnemonic: "LDL",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.DR, false, &c.LR) },
			},
			0xDF: Instruction{
				Mnemonic: "LDM",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.DR, true, &c.MR) },
			},
			0xE0: Instruction{
				Mnemonic: "LEA",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.ER, false, &c.AR) },
			},
			0xE1: Instruction{
				Mnemonic: "LEB",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.ER, false, &c.BR) },
			},
			0xE2: Instruction{
				Mnemonic: "LEC",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.ER, false, &c.CR) },
			},
			0xE3: Instruction{
				Mnemonic: "LED",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.ER, false, &c.DR) },
			},
			0xE4: Instruction{
				Mnemonic: "LEE",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.ER, false, &c.ER) },
			},
			0xE5: Instruction{
				Mnemonic: "LEH",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.ER, false, &c.HR) },
			},
			0xE6: Instruction{
				Mnemonic: "LEL",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.ER, false, &c.LR) },
			},
			0xE7: Instruction{
				Mnemonic: "LEM",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.ER, true, &c.MR) },
			},
			0xE8: Instruction{
				Mnemonic: "LHA",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.HR, false, &c.AR) },
			},
			0xE9: Instruction{
				Mnemonic: "LHB",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.HR, false, &c.BR) },
			},
			0xEA: Instruction{
				Mnemonic: "LHC",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.HR, false, &c.CR) },
			},
			0xEB: Instruction{
				Mnemonic: "LHD",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.HR, false, &c.DR) },
			},
			0xEC: Instruction{
				Mnemonic: "LHE",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.HR, false, &c.ER) },
			},
			0xED: Instruction{
				Mnemonic: "LHH",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.HR, false, &c.HR) },
			},
			0xEE: Instruction{
				Mnemonic: "LHL",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.HR, false, &c.LR) },
			},
			0xEF: Instruction{
				Mnemonic: "LHM",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.HR, true, &c.MR) },
			},
			0xF0: Instruction{
				Mnemonic: "LLA",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.LR, false, &c.AR) },
			},
			0xF1: Instruction{
				Mnemonic: "LLB",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.LR, false, &c.BR) },
			},
			0xF2: Instruction{
				Mnemonic: "LLC",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.LR, false, &c.CR) },
			},
			0xF3: Instruction{
				Mnemonic: "LLD",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.LR, false, &c.DR) },
			},
			0xF4: Instruction{
				Mnemonic: "LLE",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.LR, false, &c.ER) },
			},
			0xF5: Instruction{
				Mnemonic: "LLH",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.LR, false, &c.HR) },
			},
			0xF6: Instruction{
				Mnemonic: "LLL",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.LR, false, &c.LR) },
			},
			0xF7: Instruction{
				Mnemonic: "LLM",
				Execute:  func(c *CPU) bool { return loadFrom(c, false, &c.LR, true, &c.MR) },
			},
			0xF8: Instruction{
				Mnemonic: "LMA",
				Execute:  func(c *CPU) bool { return loadFrom(c, true, &c.MR, false, &c.AR) },
			},
			0xF9: Instruction{
				Mnemonic: "LMB",
				Execute:  func(c *CPU) bool { return loadFrom(c, true, &c.MR, false, &c.BR) },
			},
			0xFA: Instruction{
				Mnemonic: "LMC",
				Execute:  func(c *CPU) bool { return loadFrom(c, true, &c.MR, false, &c.CR) },
			},
			0xFB: Instruction{
				Mnemonic: "LMD",
				Execute:  func(c *CPU) bool { return loadFrom(c, true, &c.MR, false, &c.DR) },
			},
			0xFC: Instruction{
				Mnemonic: "LME",
				Execute:  func(c *CPU) bool { return loadFrom(c, true, &c.MR, false, &c.ER) },
			},
			0xFD: Instruction{
				Mnemonic: "LMH",
				Execute:  func(c *CPU) bool { return loadFrom(c, true, &c.MR, false, &c.HR) },
			},
			0xFE: Instruction{
				Mnemonic: "LML",
				Execute:  func(c *CPU) bool { return loadFrom(c, true, &c.MR, false, &c.LR) },
			},
			0xFF: Instruction{
				Mnemonic: "HLT",
				Execute:  func(c *CPU) bool { return hlt() },
			},
		},
	}
	copy(cpu.Memory[:], program)
	cpu.Memory[0x00C8] = 0xAA
	return cpu
}

func (c *CPU) getByte() uint8 {
	word := c.Memory[c.PC]
	c.PC++
	return word
}

func (c *CPU) Run(debug bool) {
	for {
		opCode := c.getByte()

		if op, ok := c.Instructions[opCode]; ok {
			fmt.Printf("[0x%02X] %s\n", opCode, c.mnemonicReplacer(op.Mnemonic))

			run := op.Execute(c)

			if debug {
				fmt.Println()
				fmt.Printf("      Flags - SF: %t, ZF: %t, PF: %t, CF: %t\n", c.SF, c.ZF, c.PF, c.CF)
				fmt.Printf("      Registers - AR: 0x%02X, BR: 0x%02X, CR: 0x%02X, DR: 0x%02X, ER: 0x%02X, HR: 0x%02X, LR: 0x%02X, MR: 0x%02X\n", c.AR, c.BR, c.CR, c.DR, c.ER, c.HR, c.LR, c.MR)
				fmt.Printf("      Stack Pointer: %d, Program Counter: 0x%02X\n", c.SP, c.PC)
				fmt.Println()
			}

			if !run {
				break
			}
		} else {
			fmt.Printf("Unknown instruction: [0x%02X]\n", opCode)
			break
		}
	}
}

func (c *CPU) mnemonicReplacer(mnemonic string) string {
	switch {
	case strings.Contains(mnemonic, "a16"):
		return strings.ReplaceAll(mnemonic, "a16", fmt.Sprintf("0x%04X", (uint16(c.Memory[c.PC+1])<<8)|uint16(c.Memory[c.PC])))
	case strings.Contains(mnemonic, "d8"):
		return strings.ReplaceAll(mnemonic, "d8", fmt.Sprintf("0x%02X", c.Memory[c.PC]))
	default:
		return mnemonic
	}
}

func (c *CPU) updateFlags(val uint8) {
	c.ZF = val == 0x00
	c.SF = val&0x80 != 0
	c.updateParityFlag(val)
}

func (c *CPU) updateParityFlag(val uint8) {
	count := 0
	for i := range 8 {
		if (val & (1 << i)) != 0 {
			count++
		}
	}
	c.PF = (count%2 == 0)
}

func (c *CPU) push(addr uint16) {
	if c.SP >= 7 {
		panic(fmt.Sprintf("stack overflow at PC: 0x%04X", c.PC))
	}
	c.Stack[c.SP] = addr
	c.SP++
}

func (c *CPU) pop() uint16 {
	if c.SP <= 0 {
		panic(fmt.Sprintf("stack underflow at PC: 0x%04X", c.PC))
	}
	c.SP--
	return c.Stack[c.SP]
}

func (c *CPU) getMR() uint8 {
	address := (uint16(c.HR) << 8) | uint16(c.LR)
	return c.Memory[address]
}

func (c *CPU) setMR(val uint8) {
	address := (uint16(c.HR) << 8) | uint16(c.LR)
	c.Memory[address] = val
}

// Instructions

func nop() bool {
	return true
}

func hlt() bool {
	return false
}

func loadFrom(c *CPU, destIsMemory bool, destReg *uint8, srcIsMemory bool, srcReg *uint8) bool {
	var val uint8
	if srcIsMemory {
		val = c.getMR()
	} else {
		val = *srcReg
	}
	if destIsMemory {
		c.setMR(val)
	} else {
		*destReg = val
	}
	return true
}

func load(c *CPU, dest *uint8) bool {
	*dest = c.getByte()
	return true
}

func inc(c *CPU, reg *uint8) bool {
	*reg++
	c.updateFlags(*reg)
	return true
}

func dec(c *CPU, reg *uint8) bool {
	*reg--
	c.updateFlags(*reg)
	return true
}

func jmp(c *CPU) bool {
	low := uint16(c.getByte())
	high := uint16(c.getByte())
	c.PC = (high << 8) | low
	return true
}

func jmpIf(c *CPU, condition bool) bool {
	if condition {
		return jmp(c)
	}
	return true
}

func addFrom(c *CPU, srcReg *uint8, isMemory bool) bool {
	var val uint8
	if isMemory {
		val = c.getMR()
	} else {
		val = *srcReg
	}
	result := uint16(c.AR) + uint16(val)
	c.AR = uint8(result & 0xFF)
	c.CF = (result > 0xFF)
	c.updateFlags(c.AR)
	return true
}

func add(c *CPU) bool {
	result := uint16(c.AR) + uint16(c.getByte())
	finalResult := uint8(result & 0xFF)
	c.AR = finalResult
	c.CF = (result > 0xFF)
	c.updateFlags(finalResult)
	return true
}

func subFrom(c *CPU, srcReg *uint8, isMemory bool) bool {
	var val uint8
	if isMemory {
		val = c.getMR()
	} else {
		val = *srcReg
	}
	result := uint16(c.AR) - uint16(val)
	finalResult := uint8(result & 0xFF)
	c.AR = finalResult
	c.CF = (c.AR < val)
	c.updateFlags(finalResult)
	return true
}

func sub(c *CPU) bool {
	data := c.getByte()
	result := uint16(c.AR) - uint16(data)
	finalResult := uint8(result & 0xFF)
	c.AR = finalResult
	c.CF = (c.AR < data) // Use the operand you just read
	c.updateFlags(finalResult)
	return true
}

func rlc(c *CPU) bool {
	msb := (c.AR & 0x80) >> 7
	c.AR = (c.AR << 1) | msb
	c.CF = (msb == 1)
	return true
}

func rrc(c *CPU) bool {
	lsb := c.AR & 0x01
	c.AR = (c.AR >> 1) | (lsb << 7)
	c.CF = (lsb == 1)
	return true
}

func ral(c *CPU) bool {
	oldBit7 := (c.AR & 0x80) >> 7
	oldCarry := uint8(0)
	if c.CF {
		oldCarry = 1
	}
	c.AR = (c.AR << 1) | oldCarry
	c.CF = (oldBit7 == 1)
	return true
}

func rar(c *CPU) bool {
	oldBit0 := c.AR & 0x01
	oldCarry := uint8(0)
	if c.CF {
		oldCarry = 0x80
	}
	c.AR = (c.AR >> 1) | oldCarry
	c.CF = (oldBit0 == 1)
	return true
}

func ret(c *CPU) bool {
	c.PC = c.pop()
	return true
}

func retIf(c *CPU, condition bool) bool {
	if condition {
		return ret(c)
	}
	return true
}

func cal(c *CPU) bool {
	low := uint16(c.getByte())
	high := uint16(c.getByte())
	target := (high << 8) | low
	c.push(c.PC)
	c.PC = target
	return true
}

func calIf(c *CPU, condition bool) bool {
	if condition {
		return cal(c)
	}
	return true
}

func rst(c *CPU, n uint8) bool {
	c.push(c.PC)
	c.PC = uint16(n * 8)
	return true
}

func aci(c *CPU) bool {
	data := c.getByte()
	carryVal := uint8(0)
	if c.CF {
		carryVal = 1
	}
	result := uint16(c.AR) + uint16(data) + uint16(carryVal)
	c.CF = (result > 0xFF)
	c.AR = uint8(result & 0xFF)
	c.updateFlags(c.AR)
	return true
}

func sbi(c *CPU) bool {
	data := c.getByte()
	borrow := uint16(0)
	if c.CF {
		borrow = 1
	}
	res := int16(c.AR) - int16(data) - int16(borrow)
	c.CF = (res < 0)
	c.AR = uint8(res & 0xFF)
	c.updateFlags(c.AR)
	return true
}

func ndi(c *CPU) bool {
	data := c.getByte()
	c.AR = c.AR & data
	c.CF = false
	c.updateFlags(c.AR)
	return true
}

func xri(c *CPU) bool {
	data := c.getByte()
	c.AR = c.AR ^ data
	c.CF = false
	c.updateFlags(c.AR)
	return true
}

func ori(c *CPU) bool {
	data := c.getByte()
	c.AR = c.AR | data
	c.CF = false
	c.updateFlags(c.AR)
	return true
}

func cpi(c *CPU) bool {
	data := c.getByte()
	res := int16(c.AR) - int16(data)
	c.CF = (res < 0)
	result8 := uint8(res & 0xFF)
	c.updateFlags(result8)
	return true
}

func unimplemented(c *CPU) bool {
	fmt.Printf("Unimplemented 0x%02X\n", c.Memory[c.PC-1])
	return false
}
