package main

import (
	"bytes"
	"os"
)

// Keep all access records outside web roots. Strip the nested request and
// response headers at the source, including on the default error logger.
// Only the explicitly appended fields are needed to attribute traffic.
const accessGlobal = ` log default {
  exclude http.log.access
  format filter {
   wrap json
   fields {
    request delete
    resp_headers delete
    user_id delete
   }
  }
 }
 log sitepilot {
  include http.log.access
  output file /var/lib/sitepilot/access/access.log {
   mode 0600
   roll_size 8MiB
   roll_interval 24h
   roll_keep 3
   roll_keep_for 168h
   roll_uncompressed
  }
  format filter {
   wrap json
   fields {
    request delete
    resp_headers delete
    user_id delete
    peer ip_mask 24 48
   }
  }
 }
`

const accessSite = ` log
 @pilotcheck {
  remote_ip 127.0.0.1 ::1
  header X-SitePilot-Probe verify
 }
 log_skip @pilotcheck
 log_append <site_id %s
 log_append <host {http.request.host}
 log_append <method {http.request.method}
 log_append <path {http.request.orig_uri.path}
 log_append <peer {http.request.remote.host}
 log_append mime {http.response.header.Content-Type}
`

// Only replace the exact 1.3 generator output, never rewrite an operator's
// edited routes. The revision and site identities stay unchanged on upgrade.
func migrateAccess(name string) error {
	old, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	st, err := decode(old)
	if err != nil {
		return err
	}
	legacy, err := st.renderConfig(false)
	if err != nil {
		return err
	}
	if !bytes.Equal(old, legacy) {
		return nil
	}
	current, err := st.render()
	if err != nil {
		return err
	}
	return writePrivate(name, current)
}
