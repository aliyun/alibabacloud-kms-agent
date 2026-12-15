package kms

import (
	"crypto/x509"
	"encoding/pem"
	"testing"
	"time"
)

// TestIncrementalRegionCaParse 解析本轮新增与轮换的内置 CA 证书,
// 校验其 CN、CA 属性、有效期及在 RegionIdAndCaMap 中的挂载关系。
func TestIncrementalRegionCaParse(t *testing.T) {
	cases := []struct {
		regionId string
		ca       string
	}{
		{"na-south-1", mxCa},
		{"ap-northeast-2", krCa},
		{"cn-north-2-gov-1", ng2Ca},
		{"ap-southeast-8", myjCa},
		{"sa-east-1", brCa},
	}
	for _, c := range cases {
		t.Run(c.regionId, func(t *testing.T) {
			cert := parseCaCertificate(t, c.ca)
			if want := "Private KMS " + c.regionId + " Second CA"; cert.Subject.CommonName != want {
				t.Fatalf("CommonName = %q, want %q", cert.Subject.CommonName, want)
			}
			assertCaValidity(t, cert)
			if RegionIdAndCaMap[c.regionId] != c.ca {
				t.Fatalf("RegionIdAndCaMap[%q] 未挂载到对应 CA 变量", c.regionId)
			}
		})
	}
}

// TestRegionIdAndCaMapParse 解析 RegionIdAndCaMap 中全部内置 CA 证书,
// 保证每个地域的证书均为当前有效的 CA 证书。
func TestRegionIdAndCaMapParse(t *testing.T) {
	for regionId, ca := range RegionIdAndCaMap {
		t.Run(regionId, func(t *testing.T) {
			assertCaValidity(t, parseCaCertificate(t, ca))
		})
	}
}

func parseCaCertificate(t *testing.T, ca string) *x509.Certificate {
	t.Helper()
	block, _ := pem.Decode([]byte(ca))
	if block == nil || block.Type != "CERTIFICATE" {
		t.Fatal("PEM 解码失败或类型不是 CERTIFICATE")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatalf("x509 解析失败: %v", err)
	}
	return cert
}

func assertCaValidity(t *testing.T, cert *x509.Certificate) {
	t.Helper()
	if !cert.IsCA {
		t.Fatal("证书不具备 CA 属性")
	}
	now := time.Now()
	if now.Before(cert.NotBefore) || now.After(cert.NotAfter) {
		t.Fatalf("证书当前不在有效期内: NotBefore=%s, NotAfter=%s", cert.NotBefore, cert.NotAfter)
	}
}
