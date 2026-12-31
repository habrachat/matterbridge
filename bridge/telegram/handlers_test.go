package btelegram

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHandleQuoteMultiline(t *testing.T) {
	b, _ := newTestBridge(t, "")
	assert.Equal(t, "my\nreply (re [T] bob one two three)", b.handleQuote("my\nreply", "bob", "one\ntwo\n\nthree"))
	assert.Equal(t, "reply (re <eve> one two)", b.handleQuote("reply", "habrabridge_bot", "<eve> one\ntwo"))

	b, _ = newTestBridge(t, "QuoteLengthLimit=5")
	assert.Equal(t, "reply (re [T] bob one t...)", b.handleQuote("reply", "bob", "one\ntwo"))
}
