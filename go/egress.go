package otellabels

// Egress TLS posture on the client span of a model or tool request. Repeat
// calls on one span keep the weakest posture, and a verified call followed by
// one with verification off on the same span is recorded as a downgrade even
// when the caller didn't say so: that retry is the nanobot bug. A switch to
// plain HTTP is a different URL and is not detected. Enums only: no host, URL
// or certificate data.

import (
	"fmt"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// tlsStrength orders the postures, strongest first. not_tls is weakest:
// nothing was encrypted at all.
var tlsStrength = map[string]int{string(TLSFull): 3, string(TLSCustomCA): 2, string(TLSOff): 1, string(TLSNotTLS): 0}

func tlsVerified(v string) bool { return v == string(TLSFull) || v == string(TLSCustomCA) }

// EgressTLS is the posture of one request's connection.
type EgressTLS struct {
	Verify EgressTLSVerify
	// Downgrade "" means DowngradeNone. Pass DowngradeRetryUnverified when
	// the unverified retry is a separate span; within one span it is detected.
	Downgrade EgressTLSDowngrade
}

// MarkEgressTLS records the TLS posture of the connection that carried this
// request. An invalid value, or a verified Verify (TLSFull, TLSCustomCA) with
// DowngradeRetryUnverified, returns an error and writes nothing.
//
// A second call on the same span keeps the weakest posture (full > custom_ca >
// off > not_tls). If the span's posture so far is verified (full/custom_ca)
// and this call is TLSOff, tls_downgrade becomes retry_unverified. The span
// keeps no call history, so once an unverified posture is recorded a later
// TLSOff is not a new downgrade (full, not_tls, off ends not_tls / none). A
// later TLSNotTLS is a different URL and is not detected. retry_unverified
// never goes back to none on one span. A span whose attributes cannot be read
// has nothing to merge with, so each call is written as given.
func MarkEgressTLS(span trace.Span, t EgressTLS) error {
	if unusable(span) {
		return nil
	}
	if t.Downgrade == "" {
		t.Downgrade = DowngradeNone
	}
	if err := checkEnum("egress tls verify", t.Verify, egressTLSVerifies); err != nil {
		return err
	}
	if err := checkEnum("egress tls downgrade", t.Downgrade, egressTLSDowngrades); err != nil {
		return err
	}
	verify, downgrade := string(t.Verify), string(t.Downgrade)
	if tlsVerified(verify) && t.Downgrade == DowngradeRetryUnverified {
		return fmt.Errorf("otellabels: egress tls downgrade %q needs an unverified connection, got verify %q", downgrade, verify)
	}
	if v, ok, _ := existing(span, KeyEgressTLSVerify); ok && v.Type() == attribute.STRING {
		if earlier, known := tlsStrength[v.AsString()]; known {
			if tlsVerified(v.AsString()) && verify == string(TLSOff) {
				downgrade = string(DowngradeRetryUnverified)
			}
			if earlier < tlsStrength[verify] {
				verify = v.AsString()
			}
		}
	}
	// Never goes back to none on one span.
	if d, ok, _ := existing(span, KeyEgressTLSDowngrade); ok && d.Type() == attribute.STRING &&
		d.AsString() == string(DowngradeRetryUnverified) {
		downgrade = string(DowngradeRetryUnverified)
	}
	safely(func() {
		span.SetAttributes(attribute.String(KeyEgressTLSVerify, verify), attribute.String(KeyEgressTLSDowngrade, downgrade))
	})
	return nil
}
