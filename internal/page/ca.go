package page

import (
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"strings"
)

// CABytes is the current CA material served to browsers.
type CABytes struct {
	PEM []byte
	DER []byte
}

func parseCA(data map[string][]byte) (CABytes, error) {
	raw := data["ca.crt"]
	if len(raw) == 0 {
		raw = data["tls.crt"]
	}
	if len(raw) == 0 {
		return CABytes{}, fmt.Errorf("secret has no ca.crt or tls.crt")
	}
	block, _ := pem.Decode(raw)
	var der []byte
	var pemBytes []byte
	if block != nil {
		der = block.Bytes
		pemBytes = pem.EncodeToMemory(block)
	} else {
		if _, err := x509.ParseCertificate(raw); err != nil {
			return CABytes{}, fmt.Errorf("ca is neither PEM nor DER: %w", err)
		}
		der = raw
		pemBytes = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	}
	if _, err := x509.ParseCertificate(der); err != nil {
		return CABytes{}, fmt.Errorf("parse certificate: %w", err)
	}
	return CABytes{PEM: pemBytes, DER: der}, nil
}

func mobileconfig(der []byte) []byte {
	sum := sha1.Sum(der)
	uuid := uuidFromSHA1(sum)
	b64 := base64.StdEncoding.EncodeToString(der)
	// Apple Configurator-style signed-less profile. Identifier is generic.
	body := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>PayloadContent</key>
	<array>
		<dict>
			<key>PayloadCertificateFileName</key>
			<string>lan-ca.cer</string>
			<key>PayloadContent</key>
			<data>%s</data>
			<key>PayloadDescription</key>
			<string>Root certificate for LAN HTTPS services listed on this page.</string>
			<key>PayloadDisplayName</key>
			<string>LAN root CA</string>
			<key>PayloadIdentifier</key>
			<string>io.homestart.ca</string>
			<key>PayloadType</key>
			<string>com.apple.security.root</string>
			<key>PayloadUUID</key>
			<string>%s</string>
			<key>PayloadVersion</key>
			<integer>1</integer>
		</dict>
	</array>
	<key>PayloadDisplayName</key>
	<string>LAN root CA</string>
	<key>PayloadIdentifier</key>
	<string>io.homestart.profile</string>
	<key>PayloadRemovalDisallowed</key>
	<false/>
	<key>PayloadType</key>
	<string>Configuration</string>
	<key>PayloadUUID</key>
	<string>%s</string>
	<key>PayloadVersion</key>
	<integer>1</integer>
</dict>
</plist>
`, b64, uuid, uuidFromSHA1(sha1.Sum([]byte("profile:"+hex.EncodeToString(sum[:])))))
	return []byte(strings.ReplaceAll(body, "\t", "  "))
}

func uuidFromSHA1(sum [sha1.Size]byte) string {
	// RFC 4122 version 5-ish layout from the digest; stable for a given cert.
	b := sum
	b[6] = (b[6] & 0x0f) | 0x50
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
