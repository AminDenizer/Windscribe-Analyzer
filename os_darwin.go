//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>

static int quitWindscribe(void) {
    @autoreleasepool {
        for (NSRunningApplication *app in
             [NSRunningApplication runningApplicationsWithBundleIdentifier:@"com.windscribe.client"]) {
            if (![app terminate]) {
                return 0;
            }
        }
        return 1;
    }
}
*/
import "C"

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
)

func defaultWindscribeCLIPath() string {
	candidates := []string{
		"/Applications/Windscribe.app/Contents/MacOS/windscribe-cli",
		"/usr/local/bin/windscribe-cli",
		"/opt/homebrew/bin/windscribe-cli",
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	if p, err := exec.LookPath("windscribe-cli"); err == nil {
		return p
	}
	return "/Applications/Windscribe.app/Contents/MacOS/windscribe-cli"
}

func prepareCmd(cmd *exec.Cmd) {
	// No window-hiding needed on macOS
}

func openFileInOS(filePath string) error {
	cmd := exec.Command("open", filePath)
	return cmd.Start()
}

func killPlatformVPNHelpers() {
	for _, proc := range []string{"windscribeopenvpn", "windscribewstunnel"} {
		cmd := exec.Command("pkill", "-f", proc)
		prepareCmd(cmd)
		_ = cmd.Run()
	}
}

func restartPlatformWindscribeApp() {
	killPlatformVPNHelpers()
}

func applyPlatformConnectionTweaks(ctx context.Context, config TestConfig, logger func(string)) error {
	// 0. Master Injection Gate: Zero-Touch mode leaves client completely untouched
	if !config.MasterInjection {
		logger("Master Injection disabled (Zero-Touch mode): Leaving Windscribe engine settings untouched.")
		return nil
	}

	return applyMacEngine(ctx, config, logger)
}

func getPlatformWindscribeTraffic() (uint64, uint64, bool) {
	return 0, 0, false
}

func getPlatformWindscribeTrafficForProtocol(_ string) (uint64, uint64, bool) {
	return getPlatformWindscribeTraffic()
}

func readPlatformClientSettings() (*ClientSettingsSnapshot, error) {
	macEngineMu.Lock()
	defer macEngineMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, engine, err := readMacEngine(ctx)
	if err != nil {
		return nil, err
	}
	return &engine.settings, nil
}

const simpleCryptKey uint64 = 0x4572A4ACF31A31BA

func getKeyParts() [8]byte {
	var parts [8]byte
	for i := 0; i < 8; i++ {
		parts[i] = byte((simpleCryptKey >> (8 * i)) & 0xFF)
	}
	return parts
}

func decryptSimpleCrypt(cipherB64 string) ([]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(cipherB64)
	if err != nil {
		return nil, fmt.Errorf("base64 decode error: %w", err)
	}
	if len(raw) < 3 || raw[0] != 0x03 {
		return nil, fmt.Errorf("invalid simplecrypt header")
	}

	flags := raw[1]
	data := make([]byte, len(raw)-2)
	copy(data, raw[2:])

	keyParts := getKeyParts()
	var lastChar byte = 0
	for i := 0; i < len(data); i++ {
		curr := data[i]
		data[i] = curr ^ lastChar ^ keyParts[i%8]
		lastChar = curr
	}

	if len(data) < 1 {
		return nil, fmt.Errorf("payload too short")
	}
	data = data[1:] // chop random byte

	if (flags & 0x02) != 0 {
		if len(data) < 2 {
			return nil, fmt.Errorf("payload too short for checksum")
		}
		data = data[2:] // chop 2-byte checksum
	}

	if (flags & 0x01) != 0 {
		if len(data) < 4 {
			return nil, fmt.Errorf("payload too short for compressed len")
		}
		r, err := zlib.NewReader(bytes.NewReader(data[4:]))
		if err != nil {
			return nil, fmt.Errorf("zlib reader error: %w", err)
		}
		defer r.Close()
		decompressed, err := io.ReadAll(r)
		if err != nil {
			return nil, fmt.Errorf("zlib read error: %w", err)
		}
		data = decompressed
	}

	return data, nil
}

func encryptSimpleCrypt(plaintext []byte) (string, error) {
	var compressed bytes.Buffer
	var uncompressedLen [4]byte
	binary.BigEndian.PutUint32(uncompressedLen[:], uint32(len(plaintext)))
	compressed.Write(uncompressedLen[:])

	zw, err := zlib.NewWriterLevel(&compressed, zlib.BestCompression)
	if err != nil {
		return "", err
	}
	if _, err := zw.Write(plaintext); err != nil {
		return "", err
	}
	if err := zw.Close(); err != nil {
		return "", err
	}

	flags := byte(0x01) // compression only
	randomByte := byte(0x42)
	ba := make([]byte, 1+compressed.Len())
	ba[0] = randomByte
	copy(ba[1:], compressed.Bytes())

	keyParts := getKeyParts()
	var lastChar byte = 0
	for i := 0; i < len(ba); i++ {
		curr := ba[i] ^ keyParts[i%8] ^ lastChar
		ba[i] = curr
		lastChar = curr
	}

	result := make([]byte, 2+len(ba))
	result[0] = 0x03
	result[1] = flags
	copy(result[2:], ba)

	return base64.StdEncoding.EncodeToString(result), nil
}

func decodeQString(data []byte, offset int) (string, int, bool) {
	if offset+4 > len(data) {
		return "", offset, false
	}
	l := binary.BigEndian.Uint32(data[offset : offset+4])
	offset += 4
	if l == 0xFFFFFFFF || l == 0 {
		return "", offset, true
	}
	if l%2 != 0 || offset+int(l) > len(data) {
		return "", offset, false
	}
	u16 := make([]uint16, l/2)
	for i := 0; i < int(l)/2; i++ {
		u16[i] = binary.BigEndian.Uint16(data[offset+i*2 : offset+i*2+2])
	}
	return string(utf16.Decode(u16)), offset + int(l), true
}

func encodeQString(s string) []byte {
	if s == "" {
		res := make([]byte, 4)
		binary.BigEndian.PutUint32(res, 0xFFFFFFFF)
		return res
	}
	u16 := utf16.Encode([]rune(s))
	byteLen := len(u16) * 2
	res := make([]byte, 4+byteLen)
	binary.BigEndian.PutUint32(res[:4], uint32(byteLen))
	for i, v := range u16 {
		binary.BigEndian.PutUint16(res[4+i*2:4+i*2+2], v)
	}
	return res
}

const macWindscribeDomain = "com.windscribe.Windscribe2"
const macWindscribeApp = "/Applications/Windscribe.app"

var macEngineMu sync.Mutex
var macTweaks = []string{"Auto", "Enabled", "Disabled"}
var macRouting = []string{"Auto", "Regular", "Alternate"}
var macDNS = []string{"OS Default", "OpenDNS", "Cloudflare", "Google", "Control D"}

type macWindscribeEngine struct {
	data      []byte
	dns, tail int
	egress    uint32
	settings  ClientSettingsSnapshot
}

func parseMacWindscribeEngine(encoded string) (macWindscribeEngine, error) {
	var engine macWindscribeEngine
	data, err := decryptSimpleCrypt(encoded)
	if err != nil {
		return engine, err
	}
	unsupported := fmt.Errorf("unsupported Windscribe engine settings layout (expected Qt format v13)")
	if len(data) < 70 || binary.BigEndian.Uint32(data) != 0x7745C2AE || binary.BigEndian.Uint32(data[4:]) != 13 {
		return engine, unsupported
	}

	// Follow the upstream v13 stream through the legacy default MacAddrSpoofing object.
	_, pos, ok := decodeQString(data, 8)
	skipObject := func(size int, version uint32) {
		if !ok || pos+size > len(data) || binary.BigEndian.Uint32(data[pos:]) != version {
			ok = false
			return
		}
		pos += size
	}
	readString := func() {
		if ok {
			_, pos, ok = decodeQString(data, pos)
		}
	}
	pos += 6          // Update channel and two booleans.
	skipObject(12, 1) // Firewall settings.
	skipObject(13, 1) // Connection settings.
	skipObject(5, 1)  // API resolution settings, followed by its address.
	readString()
	skipObject(8, 1) // Proxy settings, followed by address, port and credentials.
	readString()
	pos += 4
	readString()
	readString()
	skipObject(9, 1) // Packet size.
	skipObject(5, 1) // Legacy MAC settings.
	readString()
	pos++            // Legacy auto-rotate.
	skipObject(8, 2) // Legacy selected NetworkInterface version and index.
	readString()
	readString()
	readString()
	pos += 9 // Interface type, trust type and active state.
	readString()
	pos += 4 // Metric.
	readString()
	pos += 4 // MTU.
	if !ok || pos+8 > len(data) || binary.BigEndian.Uint32(data[pos:]) != 0 {
		return engine, unsupported
	}
	pos += 4 // Empty legacy network-interface list.
	dns := binary.BigEndian.Uint32(data[pos:])
	if dns >= uint32(len(macDNS)) {
		return engine, unsupported
	}

	// The v13 tail follows an API padding boolean and a v1 DecoyTrafficSettings.
	for offset := pos + 14; offset <= len(data)-20; offset++ {
		decoy := offset - 9
		if data[offset-10] > 1 || binary.BigEndian.Uint32(data[decoy:]) != 1 ||
			data[decoy+4] > 1 || binary.BigEndian.Uint32(data[decoy+5:]) > 2 {
			continue
		}
		preset, next, ok := decodeQString(data, offset)
		if !ok || next+16 > len(data) {
			continue
		}
		routing := binary.BigEndian.Uint32(data[next:])
		tweaks := binary.BigEndian.Uint32(data[next+4:])
		egress := binary.BigEndian.Uint32(data[next+8:])
		sni, end, ok := decodeQString(data, next+12)
		if !ok || end != len(data) || routing > 2 || tweaks > 2 || egress > 1 {
			continue
		}
		if engine.data != nil {
			return macWindscribeEngine{}, unsupported
		}
		engine = macWindscribeEngine{data: data, dns: pos, tail: offset, egress: egress,
			settings: ClientSettingsSnapshot{AmneziaConfig: preset, CustomSNI: sni,
				ProtocolTweaksMode: macTweaks[tweaks], ServerRouting: macRouting[routing],
				LargeTLS: data[offset-10] == 1, InternalDNS: macDNS[dns]}}
	}
	if engine.data == nil {
		return engine, unsupported
	}
	return engine, nil
}

func (engine macWindscribeEngine) encode(settings ClientSettingsSnapshot) (string, error) {
	tweaks := slices.Index(macTweaks, settings.ProtocolTweaksMode)
	routing := slices.Index(macRouting, settings.ServerRouting)
	dns := slices.Index(macDNS, settings.InternalDNS)
	if tweaks < 0 || routing < 0 || dns < 0 {
		return "", fmt.Errorf("invalid Windscribe protocol tweaks, routing or DNS setting")
	}
	data := bytes.Clone(engine.data[:engine.tail])
	binary.BigEndian.PutUint32(data[engine.dns:], uint32(dns))
	data[engine.tail-10] = 0
	if settings.LargeTLS {
		data[engine.tail-10] = 1
	}
	data = append(data, encodeQString(settings.AmneziaConfig)...)
	data = binary.BigEndian.AppendUint32(data, uint32(routing))
	data = binary.BigEndian.AppendUint32(data, uint32(tweaks))
	data = binary.BigEndian.AppendUint32(data, engine.egress)
	data = append(data, encodeQString(settings.CustomSNI)...)
	return encryptSimpleCrypt(data)
}

func macEngineDefaults(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, "/usr/bin/defaults", args...).Output()
	return strings.TrimSpace(string(out)), err
}

func readMacEngine(ctx context.Context) (string, macWindscribeEngine, error) {
	encoded, err := macEngineDefaults(ctx, "read", macWindscribeDomain, "engineSettings")
	if err != nil {
		return "", macWindscribeEngine{}, fmt.Errorf("read Windscribe engine settings: %w", err)
	}
	engine, err := parseMacWindscribeEngine(encoded)
	return encoded, engine, err
}

func macWindscribeRunning(ctx context.Context) (bool, error) {
	err := exec.CommandContext(ctx, "/usr/bin/pgrep", "-x", "Windscribe").Run()
	if status, ok := err.(*exec.ExitError); ok && status.ExitCode() == 1 {
		return false, nil
	}
	return err == nil, err
}

func waitMacWindscribe(ctx context.Context, running bool) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()
	for {
		current, err := macWindscribeRunning(ctx)
		if err != nil || current == running {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}

func applyMacEngine(ctx context.Context, config TestConfig, logger func(string)) (result error) {
	macEngineMu.Lock()
	defer macEngineMu.Unlock()

	original, engine, err := readMacEngine(ctx)
	if err != nil {
		return err
	}
	if config.ClientBaseline == nil {
		return fmt.Errorf("read Windscribe settings before applying changes")
	}
	baseline := *config.ClientBaseline
	settings := engine.settings
	if config.ProtocolTweaksMode != baseline.ProtocolTweaksMode {
		settings.ProtocolTweaksMode = config.ProtocolTweaksMode
	}
	if config.ServerRouting != baseline.ServerRouting {
		settings.ServerRouting = config.ServerRouting
	}
	if config.InternalDNS != baseline.InternalDNS {
		settings.InternalDNS = config.InternalDNS
	}
	if config.LargeTLS != baseline.LargeTLS {
		settings.LargeTLS = config.LargeTLS
	}
	if config.AmneziaConfig != baseline.AmneziaConfig {
		settings.AmneziaConfig = config.AmneziaConfig
	}
	if config.CustomSNI != baseline.CustomSNI {
		settings.CustomSNI = config.CustomSNI
	}
	if settings == engine.settings {
		logger("Windscribe settings already match.")
		return nil
	}
	encoded, err := engine.encode(settings)
	if err != nil {
		return err
	}
	running, err := macWindscribeRunning(ctx)
	if err != nil {
		return err
	}
	if running {
		if C.quitWindscribe() == 0 {
			return fmt.Errorf("Windscribe did not accept the quit request")
		}
		if err := waitMacWindscribe(ctx, false); err != nil {
			return fmt.Errorf("wait for Windscribe to quit: %w", err)
		}
	}
	defer func() {
		if !running {
			return
		}
		cleanup, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := exec.CommandContext(cleanup, "/usr/bin/open", macWindscribeApp).Run()
		if err == nil {
			err = waitMacWindscribe(cleanup, true)
		}
		if err != nil {
			result = errors.Join(result, fmt.Errorf("reopen Windscribe: %w", err))
		}
	}()
	current, _, err := readMacEngine(ctx)
	if err != nil {
		return err
	}
	if current != original {
		return fmt.Errorf("Windscribe settings changed while the client was closing")
	}
	if _, err := macEngineDefaults(ctx, "write", macWindscribeDomain, "engineSettings", "-string", encoded); err != nil {
		return fmt.Errorf("write Windscribe engine settings: %w", err)
	}
	_, actual, err := readMacEngine(ctx)
	if err != nil || actual.settings != settings {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, restoreErr := macEngineDefaults(cleanup, "write", macWindscribeDomain, "engineSettings", "-string", original); restoreErr != nil {
			return fmt.Errorf("verify new Windscribe settings failed and restore failed: %w", restoreErr)
		}
		return fmt.Errorf("verify new Windscribe settings failed; original settings restored")
	}
	logger("Wrote and verified Windscribe engine preferences on macOS.")
	return nil
}
