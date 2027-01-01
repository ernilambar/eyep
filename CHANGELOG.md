# Changelog

## 1.3.0 - 2026-12-30

- Changed: Dropped Intel macOS builds; macOS 15 on Apple Silicon is now the minimum
- Changed: Minimum Go version for building from source is 1.27
- Changed: Boolean flags accept the --flag=value form, e.g. --ip-only=true

## 1.2.0 - 2026-11-14

- Changed: Rewrote the CLI in Go and distribute it as a prebuilt static binary
- Changed: Removed the runtime dependency on `curl` and `jq`
- Changed: `VERSION` is the single source of truth

## 1.1.0 - 2026-10-29

- Added: Stricter IPv6 validation, including compressed and IPv4-mapped forms
- Changed: Network requests now use a 5 second connect timeout and 10 second total timeout
- Changed: `jq` is required only for table output; `-j` and `-i` work without it
- Changed: Usage text is sent to stderr when printed after an error
- Fixed: Reject an invalid public IP response before using it for the lookup

## 1.0.2 - 2026-08-23

- Added: ISP, organization, and AS details in table output
- Changed: Switched the IP lookup endpoint from freeipapi.com to ip-api.com

## 1.0.1 - 2026-08-22

- Changed: IPv4 is now the default; `-6` overrides it

## 1.0.0 - 2026-08-04

- Initial release
