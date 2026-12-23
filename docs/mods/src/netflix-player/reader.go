package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html"
)

var readerClient = &http.Client{Timeout: 20 * time.Second}

func validHTTPURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, errors.New("only http and https URLs are supported")
	}
	if u.Host == "" {
		return nil, errors.New("missing host")
	}
	return u, nil
}

func fetchReaderPage(raw string) ReaderPage {
	u, err := validHTTPURL(raw)
	if err != nil {
		return ReaderPage{Title: "Error", URL: raw, HTML: "<p>" + escapeHTML(err.Error()) + "</p>", Error: err.Error()}
	}
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return ReaderPage{Title: "Error", URL: raw, HTML: "<p>" + escapeHTML(err.Error()) + "</p>", Error: err.Error()}
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Linux; Android 14; EngineX) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/150.0 Mobile Safari/537.36 EngineX-WebBrowser/1.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,text/plain;q=0.9,*/*;q=0.5")
	resp, err := readerClient.Do(req)
	if err != nil {
		return ReaderPage{Title: "Error", URL: raw, HTML: "<p>" + escapeHTML(err.Error()) + "</p>", Error: err.Error()}
	}
	defer resp.Body.Close()
	finalURL := resp.Request.URL.String()
	ctype := strings.ToLower(resp.Header.Get("Content-Type"))
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		msg := fmt.Sprintf("HTTP %d", resp.StatusCode)
		return ReaderPage{Title: msg, URL: finalURL, HTML: "<p>" + escapeHTML(msg) + "</p>", Error: msg}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 3<<20))
	if err != nil {
		return ReaderPage{Title: "Error", URL: finalURL, HTML: "<p>" + escapeHTML(err.Error()) + "</p>", Error: err.Error()}
	}
	if strings.HasPrefix(ctype, "text/plain") {
		htmlText := "<pre>" + escapeHTML(string(data)) + "</pre>"
		return ReaderPage{Title: finalURL, URL: finalURL, HTML: htmlText}
	}
	doc, err := html.Parse(strings.NewReader(string(data)))
	if err != nil {
		return ReaderPage{Title: "Error", URL: finalURL, HTML: "<p>" + escapeHTML(err.Error()) + "</p>", Error: err.Error()}
	}
	title := strings.TrimSpace(findTitle(doc))
	if title == "" {
		title = finalURL
	}
	var b strings.Builder
	body := findBody(doc)
	if body == nil {
		body = doc
	}
	renderNode(&b, body, resp.Request.URL, 0)
	out := b.String()
	if len(out) > 400*1024 {
		out = out[:400*1024] + "<p>[page truncated]</p>"
	}
	if strings.TrimSpace(stripTags(out)) == "" {
		out = "<p>[empty page]</p>"
	}
	return ReaderPage{Title: title, URL: finalURL, HTML: out}
}

func findTitle(n *html.Node) string {
	if n.Type == html.ElementNode && n.Data == "title" {
		if n.FirstChild != nil {
			return n.FirstChild.Data
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if t := findTitle(c); t != "" {
			return t
		}
	}
	return ""
}

func findBody(n *html.Node) *html.Node {
	if n.Type == html.ElementNode && n.Data == "body" {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if b := findBody(c); b != nil {
			return b
		}
	}
	return nil
}

var skipTags = map[string]bool{
	"script": true, "style": true, "noscript": true, "svg": true, "canvas": true, "iframe": true,
	"template": true, "head": true, "meta": true, "link": true, "object": true, "embed": true,
}

func renderNode(b *strings.Builder, n *html.Node, base *url.URL, depth int) {
	if n == nil || depth > 80 {
		return
	}
	if n.Type == html.TextNode {
		b.WriteString(escapeHTML(normalizeSpace(n.Data)))
		return
	}
	if n.Type != html.ElementNode {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			renderNode(b, c, base, depth+1)
		}
		return
	}
	tag := strings.ToLower(n.Data)
	if skipTags[tag] {
		return
	}
	switch tag {
	case "br":
		b.WriteString("<br>")
		return
	case "p", "div", "section", "article", "main", "header", "footer", "aside":
		b.WriteString("<p>")
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			renderNode(b, c, base, depth+1)
		}
		b.WriteString("</p>")
		return
	case "h1", "h2", "h3", "h4", "h5", "h6":
		size := map[string]string{"h1": "26", "h2": "22", "h3": "19", "h4": "17", "h5": "15", "h6": "14"}[tag]
		b.WriteString(`<p><span style="font-size:` + size + `px; font-weight:700">`)
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			renderNode(b, c, base, depth+1)
		}
		b.WriteString("</span></p>")
		return
	case "li":
		b.WriteString("<p>• ")
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			renderNode(b, c, base, depth+1)
		}
		b.WriteString("</p>")
		return
	case "tr":
		b.WriteString("<p>")
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			renderNode(b, c, base, depth+1)
			if c.NextSibling != nil {
				b.WriteString(" | ")
			}
		}
		b.WriteString("</p>")
		return
	case "a":
		href := attr(n, "href")
		if href != "" && !strings.HasPrefix(strings.ToLower(href), "javascript:") {
			if abs, err := resolveURL(base, href); err == nil {
				b.WriteString(`<a href="` + escapeHTML(abs) + `">`)
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					renderNode(b, c, base, depth+1)
				}
				b.WriteString("</a>")
				return
			}
		}
	case "img":
		alt := attr(n, "alt")
		if alt != "" {
			b.WriteString("[image: " + escapeHTML(alt) + "]")
		}
		return
	case "b", "strong":
		b.WriteString("<b>")
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			renderNode(b, c, base, depth+1)
		}
		b.WriteString("</b>")
		return
	case "i", "em":
		b.WriteString("<i>")
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			renderNode(b, c, base, depth+1)
		}
		b.WriteString("</i>")
		return
	case "code", "pre":
		b.WriteString("<pre>")
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			renderNode(b, c, base, depth+1)
		}
		b.WriteString("</pre>")
		return
	case "ul", "ol":
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			renderNode(b, c, base, depth+1)
		}
		return
	}
	if blockTags[tag] {
		b.WriteString("<p>")
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		renderNode(b, c, base, depth+1)
	}
	if blockTags[tag] {
		b.WriteString("</p>")
	}
}

var blockTags = map[string]bool{
	"table": true, "thead": true, "tbody": true, "form": true, "fieldset": true, "blockquote": true,
	"nav": true, "figure": true, "figcaption": true, "dl": true, "dt": true, "dd": true,
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, key) {
			return a.Val
		}
	}
	return ""
}

func resolveURL(base *url.URL, href string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(href))
	if err != nil {
		return "", err
	}
	if base != nil {
		u = base.ResolveReference(u)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errors.New("unsupported scheme")
	}
	return u.String(), nil
}

func normalizeSpace(s string) string {
	var b strings.Builder
	prevSpace := false
	for _, r := range s {
		if r == '\n' || r == '\r' || r == '\t' || r == ' ' {
			if !prevSpace {
				b.WriteByte(' ')
				prevSpace = true
			}
			continue
		}
		prevSpace = false
		b.WriteRune(r)
	}
	return b.String()
}

func escapeHTML(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func stripTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			continue
		}
		if !inTag && r != ' ' && r != '\n' && r != '\t' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
