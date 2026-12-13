package grotto

import (
	"strconv"

	"github.com/navapbc/pondgrotto/internal/util"
)

/*
a grotto holds a reference to an active quack server.
that server needs a port and a path to store files.
for now, assume the path is filesystem-based.
*/

var serve_statement string = `
CALL quack_serve(
	'quack:localhost:{{port}}',
	token='{{token}}',
	allow_other_hostname=false
)
`

func quackInit(g *Grotto) error {
	stmt := util.Replace(serve_statement,
		map[string]string{
			"token": g.token,
			"port":  strconv.Itoa(g.port),
		})
	_, err := g.db.Exec(stmt)
	if err != nil {
		return err
	}
	return nil
}

// duckdb cannot consume the cert/pem from anywhere other than a
// real filesystem. Using an in-memory filesystem is not an option.
// holding on to this for now.
// inspired by
// https://medium.com/@shaneutt/create-sign-x509-certificates-in-golang-8ac4ae49f903
/*
var certFS afero.Fs
certFS = afero.NewMemMapFs()
func generateCertAndPem(mfs afero.Fs) error {
	// generate private key
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		log.Fatalf("Failed to generate private key: %v", err)
	}

	// create template
	serialNumberLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serialNumber, err := rand.Int(rand.Reader, serialNumberLimit)
	if err != nil {
		log.Fatalf("Failed to generate serial number: %v", err)
	}

	// it is ok if it is a long-lived cert; we are using it
	// entirely internally
	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"Local Dev"},
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		// Modern TLS clients require Subject Alternative Names (SANs)
		DNSNames:    []string{"localhost"},
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
	}

	// create the cert; DER format
	derBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
	if err != nil {
		log.Fatalf("Failed to create certificate: %v", err)
	}

	// write cert.pem into memory
	certOut, err := mfs.OpenFile("cert.pem", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		log.Fatalf("Failed to open cert.pem for writing: %v", err)
	}
	defer certOut.Close()
	if err := pem.Encode(certOut, &pem.Block{Type: "CERTIFICATE", Bytes: derBytes}); err != nil {
		log.Fatalf("Failed to write data to cert.pem: %v", err)
	}

	// write key.pem
	privBytes, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		log.Fatalf("Unable to marshal private key: %v", err)
	}
	keyOut, err := os.OpenFile("key.pem", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		log.Fatalf("Failed to open key.pem for writing: %v", err)
	}
	defer keyOut.Close()
	if err := pem.Encode(keyOut, &pem.Block{Type: "PRIVATE KEY", Bytes: privBytes}); err != nil {
		log.Fatalf("Failed to write data to key.pem: %v", err)
	}
	return nil
}
*/
