//go:build !windows

package main

// На не-Windows системах автоопределение DNS сети не поддерживается:
// остаётся только -dns-fallback (если он передан).
func networkDNS() []string {
	return nil
}
