package reader

import (
	"context"
	"github.com/google/uuid"
	"go.laravel.com/db"
	"go.laravel.com/web"
	"strconv"
	"strings"
	"unicode/utf8"
)

func social(r *web.Request, a *Account, action string, f Form) *web.Response {
	d := db.From(r)
	if action == "follow" || action == "block" {
		if err := relationship(r, a.ID, action, f); err != nil {
			return fail("This profile is unavailable. Refresh and try again.")
		}
		return web.JSON(M{"following": f.Enabled})
	}
	if uuid.Validate(f.ID) != nil {
		return web.Abort(400)
	}
	var visible bool
	if d.QueryRowContext(r, "SELECT EXISTS(SELECT FROM visible_posts($1) WHERE id=$2)", a.ID, f.ID).Scan(&visible) != nil || !visible {
		return web.Abort(404)
	}
	if action == "like" {
		sql := "DELETE FROM likes WHERE member=$1 AND post=$2"
		if f.Enabled {
			sql = "INSERT INTO likes VALUES($1,$2) ON CONFLICT DO NOTHING"
		}
		if _, err := d.ExecContext(r, sql, a.ID, f.ID); err != nil {
			return fail("Could not update this like.")
		}
		var n int
		if d.QueryRowContext(r, "SELECT count(*) FROM likes WHERE post=$1", f.ID).Scan(&n) != nil {
			return web.Abort(503)
		}
		return web.JSON(M{"likes": n})
	}
	text := strings.TrimSpace(f.Body)
	if text == "" || utf8.RuneCountInString(text) > 1600 || uuid.Validate(f.Reply) != nil || (f.Parent != "" && uuid.Validate(f.Parent) != nil) {
		return fail("Check your reply.")
	}
	if f.Parent != "" && (d.QueryRowContext(r, "SELECT EXISTS(SELECT FROM visible_replies($1,$2) WHERE id=$3)", a.ID, f.ID, f.Parent).Scan(&visible) != nil || !visible) {
		return fail("This reply is unavailable.")
	}
	var id string
	if d.QueryRowContext(r, `INSERT INTO replies(id,post,parent,author,body) VALUES($1,$2,nullif($3,'')::uuid,$4,$5)
 ON CONFLICT(id) DO UPDATE SET body=excluded.body WHERE replies.author=excluded.author AND replies.post=excluded.post AND replies.parent IS NOT DISTINCT FROM excluded.parent AND replies.body=excluded.body RETURNING id`, f.Reply, f.ID, f.Parent, a.ID, text).Scan(&id) != nil {
		return fail("Could not send this reply. Refresh and try again.")
	}
	return web.JSON(M{"id": id})
}

func Replies(r *web.Request) *web.Response {
	id := r.PathValue("id")
	if uuid.Validate(id) != nil {
		return web.Abort(400)
	}
	viewer := ""
	if me := current(r); me != nil {
		viewer = me.ID
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	focus := r.URL.Query().Get("focus")
	if offset < 0 || focus != "" && uuid.Validate(focus) != nil {
		return web.Abort(400)
	}
	rows, err := db.From(r).QueryContext(r, `WITH RECURSIVE visible AS (
 SELECT * FROM visible_replies(nullif($2,'')::uuid,$1) WHERE EXISTS(SELECT FROM visible_posts(nullif($2,'')::uuid) WHERE id=$1)),
 branch AS (SELECT * FROM visible WHERE id=nullif($4,'')::uuid UNION ALL SELECT v.* FROM visible v JOIN branch b ON v.id=b.parent),
 page AS ((SELECT * FROM visible ORDER BY created,id LIMIT 40 OFFSET $3) UNION SELECT * FROM branch)
 SELECT (SELECT count(*) FROM visible),c.id,coalesce(c.parent::text,''),c.body,to_char(c.created AT TIME ZONE 'UTC','Mon DD'),u.profile_id,u.handle,u.name,u.bio,u.avatar,EXISTS(SELECT FROM follows WHERE member=nullif($2,'')::uuid AND target=c.author)
 FROM page c JOIN users u ON u.identity=c.author ORDER BY created,c.id`, id, viewer, offset, focus)
	if err != nil {
		return web.Abort(503)
	}
	defer rows.Close()
	list := []M{}
	total := 0
	for rows.Next() {
		var id, parent, body, date, publicID, handle, name, bio, avatar string
		var following bool
		if rows.Scan(&total, &id, &parent, &body, &date, &publicID, &handle, &name, &bio, &avatar, &following) != nil {
			return web.Abort(503)
		}
		list = append(list, M{"publicId": publicID, "id": id, "parent": parent, "body": body, "date": date, "handle": handle, "name": name, "bio": bio, "avatar": avatar, "following": following})
	}
	if rows.Err() != nil {
		return web.Abort(503)
	}
	return web.JSON(M{"items": list, "total": total}).WithHeader("Cache-Control", "private, no-store")
}

// Lock the acting account so a concurrent follow can't undo a block.
func relationship(r context.Context, member, action string, f Form) error {
	return db.Transaction(r, func(ctx context.Context) error {
		tx := db.From(ctx)
		var target string
		if err := tx.QueryRowContext(ctx, "SELECT identity FROM users WHERE identity=$1 FOR UPDATE", member).Scan(&member); err != nil {
			return err
		}
		if err := tx.QueryRowContext(ctx, `SELECT identity FROM users WHERE profile_id=$1 AND handle=$2 AND NOT suspended AND identity<>$3
 AND ($4='block' OR NOT EXISTS(SELECT FROM blocks WHERE member=$3 AND target=identity))`, f.Target, f.Handle, member, action).Scan(&target); err != nil {
			return err
		}
		q := "DELETE FROM follows WHERE member=$1 AND target=$2"
		if f.Enabled {
			q = "INSERT INTO follows VALUES($1,$2) ON CONFLICT DO NOTHING"
		}
		if action == "block" {
			q = "DELETE FROM blocks WHERE member=$1 AND target=$2"
			if f.Enabled {
				q = `WITH unfollow AS (DELETE FROM follows WHERE member=$1 AND target=$2) INSERT INTO blocks VALUES($1,$2) ON CONFLICT DO NOTHING`
			}
		}
		_, err := tx.ExecContext(ctx, q, member, target)
		return err
	})
}
