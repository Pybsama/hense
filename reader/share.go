package reader

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/web"
)

const site = "https://hense.social"

type shareCard struct{ Kind, Name, Handle, Text, Tool string }

func short(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimSpace(string(r[:n-1])) + "…"
}
func postCard(p Post) shareCard {
	text := short(p.Description, 200)
	if text == "" {
		if p.Provider != "" {
			text = "A conversation with " + p.Provider
		} else {
			text = "An AI conversation"
		}
	}
	return shareCard{"post", short(p.Name, 60), p.Handle, text, p.Provider}
}
func profileCard(a Account) shareCard {
	return shareCard{"profile", short(a.Name, 60), a.Handle, short(a.Bio, 200), ""}
}
func exploreCard(tool string) shareCard {
	for _, p := range providers {
		if strings.EqualFold(p.Name, tool) {
			return shareCard{Kind: "explore", Tool: p.Name}
		}
	}
	return shareCard{Kind: "explore"}
}

func (c shareCard) version() string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte("1\x00"+strings.Join([]string{c.Kind, c.Name, c.Handle, c.Text, c.Tool}, "\x00"))))[:16]
}
func (c shareCard) metadata(key string) head.Head {
	title, desc, path, kind := "Hense · See what people are doing with AI", "Discover what people build with AI and read the conversations behind their work.", "/", "website"
	switch c.Kind {
	case "post":
		title = short(c.Text, 66) + " · @" + c.Handle + " on Hense"
		desc = c.Text
		path, kind = "/p/"+key, "article"
	case "profile":
		title = strings.TrimSpace(c.Name + " (@" + c.Handle + ") · Hense")
		desc = c.Text
		if desc == "" {
			desc = "See what @" + c.Handle + " is building with AI on Hense."
		}
		path, kind = "/u/"+key, "profile"
	case "explore":
		path = "/explore"
		title = "Explore AI projects · Hense"
		if c.Tool != "" {
			title = "Explore " + c.Tool + " projects · Hense"
			desc = "See what people are making with " + c.Tool + " and read the conversations behind their projects."
			path += "?tool=" + url.QueryEscape(c.Tool)
		}
	}
	imageURL := site + "/og/" + c.Kind + "/" + key + ".png?v=" + c.version()
	return head.Head{Title: title, TitleTemplate: "%s", Description: desc, Type: kind, SiteName: "Hense", Canonical: head.CanonicalURL(site + path), TwitterCard: "summary_large_image", Images: []head.Image{{URL: imageURL, Width: 1200, Height: 630, Alt: title}}, Meta: map[string]string{"og:url": site + path, "og:image:type": "image/png"}}
}

// Check public visibility before every cache lookup, independent of the caller's session.
// Never retrieve the transcript, private account fields or uploaded media for a card.
func publicCard(ctx context.Context, kind, key string) (shareCard, error) {
	switch kind {
	case "home":
		if key == "index" {
			return shareCard{Kind: "home"}, nil
		}
	case "explore":
		c := exploreCard(key)
		if key == "all" || c.Tool != "" {
			return c, nil
		}
	case "post":
		if uuid.Validate(key) != nil {
			break
		}
		var p Post
		var source string
		err := db.From(ctx).QueryRowContext(ctx, `SELECT coalesce(u.name,''),coalesce(u.handle,p.handle),p.description,p.source_url FROM visible_posts(NULL) p LEFT JOIN users u ON u.identity=p.owner WHERE p.id=$1`, key).Scan(&p.Name, &p.Handle, &p.Description, &source)
		if err != nil {
			return shareCard{}, err
		}
		p.Provider = providerName(source)
		return postCard(p), nil
	case "profile":
		if !handlePattern.MatchString(key) {
			break
		}
		a := Account{Handle: key}
		if key != "local" {
			if err := db.From(ctx).QueryRowContext(ctx, "SELECT name,bio FROM users WHERE handle=$1 AND NOT suspended", key).Scan(&a.Name, &a.Bio); err != nil {
				return shareCard{}, err
			}
		}
		return profileCard(a), nil
	}
	return shareCard{}, sql.ErrNoRows
}

func ShareImage(r *web.Request) *web.Response {
	key, ok := strings.CutSuffix(r.PathValue("file"), ".png")
	if !ok {
		return web.Abort(404)
	}
	c, err := publicCard(r, r.PathValue("kind"), key)
	if errors.Is(err, sql.ErrNoRows) {
		return web.Abort(404)
	}
	if err != nil {
		return web.Abort(503)
	}
	tag := `"` + c.version() + `"`
	cache := "public, max-age=0, must-revalidate"
	if c.Kind == "home" || c.Kind == "explore" {
		cache = "public, max-age=86400"
	}
	res := web.Text("").WithHeader("Content-Type", "image/png").WithHeader("Cache-Control", cache).WithHeader("ETag", tag)
	if r.Header.Get("If-None-Match") == tag {
		return res.WithStatus(304)
	}
	res.Body, err = c.png()
	if err != nil {
		return web.Abort(503)
	}
	return res
}
