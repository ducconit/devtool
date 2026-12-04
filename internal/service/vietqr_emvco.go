package service

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"devtool/internal/domain"
)

var vietQRBankRegistry = []domain.VietQRBankInfo{
	{Code: "MB", BIN: "970422", ShortName: "MBBank", FullName: "Ngân hàng TMCP Quân đội"},
	{Code: "VCB", BIN: "970436", ShortName: "Vietcombank", FullName: "Ngân hàng TMCP Ngoại Thương Việt Nam"},
	{Code: "TCB", BIN: "970407", ShortName: "Techcombank", FullName: "Ngân hàng TMCP Kỹ thương Việt Nam"},
	{Code: "BIDV", BIN: "970418", ShortName: "BIDV", FullName: "Ngân hàng TMCP Đầu tư và Phát triển Việt Nam"},
	{Code: "ICB", BIN: "970415", ShortName: "VietinBank", FullName: "Ngân hàng TMCP Công thương Việt Nam"},
	{Code: "ACB", BIN: "970416", ShortName: "ACB", FullName: "Ngân hàng TMCP Á Châu"},
	{Code: "VPB", BIN: "970432", ShortName: "VPBank", FullName: "Ngân hàng TMCP Việt Nam Thịnh Vượng"},
	{Code: "TPB", BIN: "970423", ShortName: "TPBank", FullName: "Ngân hàng TMCP Tiên Phong"},
	{Code: "STB", BIN: "970403", ShortName: "Sacombank", FullName: "Ngân hàng TMCP Sài Gòn Thương Tín"},
	{Code: "VIB", BIN: "970441", ShortName: "VIB", FullName: "Ngân hàng TMCP Quốc tế Việt Nam"},
	{Code: "HDB", BIN: "970437", ShortName: "HDBank", FullName: "Ngân hàng TMCP Phát triển TP.HCM"},
	{Code: "OCB", BIN: "970448", ShortName: "OCB", FullName: "Ngân hàng TMCP Phương Đông"},
	{Code: "MSB", BIN: "970426", ShortName: "MSB", FullName: "Ngân hàng TMCP Hàng Hải"},
	{Code: "SHB", BIN: "970443", ShortName: "SHB", FullName: "Ngân hàng TMCP Sài Gòn - Hà Nội"},
	{Code: "EIB", BIN: "970431", ShortName: "Eximbank", FullName: "Ngân hàng TMCP Xuất Nhập khẩu Việt Nam"},
	{Code: "LPB", BIN: "970449", ShortName: "LPBank", FullName: "Ngân hàng TMCP Lộc Phát Việt Nam"},
	{Code: "VBA", BIN: "970405", ShortName: "Agribank", FullName: "Ngân hàng Nông nghiệp và Phát triển Nông thôn Việt Nam"},
	{Code: "SEAB", BIN: "970440", ShortName: "SeABank", FullName: "Ngân hàng TMCP Đông Nam Á"},
	{Code: "NAB", BIN: "970428", ShortName: "NamABank", FullName: "Ngân hàng TMCP Nam Á"},
	{Code: "BAB", BIN: "970409", ShortName: "BacABank", FullName: "Ngân hàng TMCP Bắc Á"},
}

var vietQRBankAliases = map[string]string{
	"MBBANK":      "MB",
	"VIETCOMBANK": "VCB",
	"TECHCOMBANK": "TCB",
	"VIETINBANK":  "ICB",
	"VTB":         "ICB",
	"AGRIBANK":    "VBA",
	"VPBANK":      "VPB",
	"TPBANK":      "TPB",
	"SACOMBANK":   "STB",
	"HDBANK":      "HDB",
}

// LookupVietQRBank resolves a bank code, alias, or 6-digit NAPAS BIN to bank metadata.
func LookupVietQRBank(codeOrBIN string) (domain.VietQRBankInfo, bool) {
	key := strings.ToUpper(strings.TrimSpace(codeOrBIN))
	if alias, ok := vietQRBankAliases[key]; ok {
		key = alias
	}
	for _, b := range vietQRBankRegistry {
		if b.Code == key || b.BIN == key || strings.ToUpper(b.ShortName) == key {
			return b, true
		}
	}
	return domain.VietQRBankInfo{}, false
}

// ListSupportedVietQRBanks returns supported Vietnamese banks ordered by code.
func ListSupportedVietQRBanks() []domain.VietQRBankInfo {
	out := make([]domain.VietQRBankInfo, len(vietQRBankRegistry))
	copy(out, vietQRBankRegistry)
	sort.Slice(out, func(i, j int) bool {
		return out[i].Code < out[j].Code
	})
	return out
}

func formatEMVTLV(tag, value string) string {
	return fmt.Sprintf("%s%02d%s", tag, len(value), value)
}

func sanitizeASCIICommandText(s string, maxLen int) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(s) {
		if r >= 0x20 && r <= 0x7e && (unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || r == '-' || r == '_' || r == '.') {
			b.WriteRune(r)
		}
	}
	out := strings.TrimSpace(b.String())
	if maxLen > 0 && len(out) > maxLen {
		return out[:maxLen]
	}
	return out
}

func crc16CCITTFalse(data string) string {
	var crc uint16 = 0xFFFF
	for i := 0; i < len(data); i++ {
		crc ^= uint16(data[i]) << 8
		for j := 0; j < 8; j++ {
			if (crc & 0x8000) != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return fmt.Sprintf("%04X", crc)
}

// BuildVietQREMVCoPayload builds a standard NAPAS 247 VietQR EMVCo TLV string ending with CRC16 tag 63.
func BuildVietQREMVCoPayload(bankCode, bankAccount string, amount int64, content string, qrType int64) string {
	bin := "970422"
	if bank, ok := LookupVietQRBank(bankCode); ok {
		bin = bank.BIN
	} else {
		trimmed := strings.TrimSpace(bankCode)
		if len(trimmed) == 6 {
			bin = trimmed
		}
	}

	acct := sanitizeASCIICommandText(bankAccount, 19)
	if acct == "" {
		acct = domain.DefaultVietQRBankAccount
	}

	// Tag 01: 11 static, 12 dynamic
	pointOfInitiation := "11"
	if qrType != 1 || amount > 0 {
		pointOfInitiation = "12"
	}

	// Tag 38 -> 01 (Beneficiary Organization): BIN (00) + Account (01)
	org := formatEMVTLV("00", bin) + formatEMVTLV("01", acct)
	tag38 := formatEMVTLV("00", "A000000727") + formatEMVTLV("01", org) + formatEMVTLV("02", "QRIBFTTA")

	var sb strings.Builder
	sb.WriteString(formatEMVTLV("00", "01"))
	sb.WriteString(formatEMVTLV("01", pointOfInitiation))
	sb.WriteString(formatEMVTLV("38", tag38))
	sb.WriteString(formatEMVTLV("53", "704"))
	if amount > 0 {
		sb.WriteString(formatEMVTLV("54", fmt.Sprintf("%d", amount)))
	}
	sb.WriteString(formatEMVTLV("58", "VN"))

	purpose := sanitizeASCIICommandText(content, 25)
	if purpose != "" {
		addData := formatEMVTLV("08", purpose)
		sb.WriteString(formatEMVTLV("62", addData))
	}

	sb.WriteString("6304")
	raw := sb.String()
	return raw + crc16CCITTFalse(raw)
}
