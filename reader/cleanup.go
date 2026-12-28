package reader

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"regexp"

	"go.laravel.com/db"
	"go.laravel.com/schedule"
)

func Schedule(_ context.Context, s *schedule.Schedule) {
	s.Call("check-stale-sources", recheck).EveryMinute()
	s.Call("remove-expired-drafts", cleanup).Daily()
}

var uploadName = regexp.MustCompile(`^[a-f0-9-]{36}\.(jpg|webm|mp4)$`)

func cleanup(ctx context.Context) error {
	d := db.From(ctx)
	for _, sql := range []string{
		"DELETE FROM auth_events WHERE stamp<now()-interval '10 minutes'",
		"DELETE FROM reads WHERE day<current_date-14",
		"DELETE FROM previews WHERE created<now()-interval '30 minutes'",
		"DELETE FROM sources s WHERE checked_at<now()-interval '24 hours' AND NOT EXISTS(SELECT FROM posts WHERE source_url=s.url) AND NOT EXISTS(SELECT FROM previews WHERE url=s.url)",
		"DELETE FROM challenges WHERE expires<now()",
		"DELETE FROM codes WHERE issued<now()-interval '10 minutes'",
	} {
		if _, e := d.ExecContext(ctx, sql); e != nil {
			return e
		}
	}
	// Remove only idle files. Attaching an upload renews its age before publication.
	_, e := d.ExecContext(ctx, `WITH expired AS (DELETE FROM media m WHERE created<now()-interval '7 days'
 AND NOT EXISTS(SELECT FROM posts WHERE media_id=m.id::text)
 AND NOT EXISTS(SELECT FROM users WHERE avatar=m.id::text)
 RETURNING m.id::text||'.'||m.ext) INSERT INTO discarded_files SELECT * FROM expired ON CONFLICT DO NOTHING`)
	if e != nil {
		return e
	}
	rows, e := d.QueryContext(ctx, `SELECT name FROM discarded_files`)
	if e != nil {
		return e
	}
	defer rows.Close()
	var last error
	for rows.Next() {
		var name string
		if e := rows.Scan(&name); e != nil {
			return e
		}
		if uploadName.MatchString(name) {
			if e := os.Remove(filepath.Join("storage/uploads", name)); e != nil && !os.IsNotExist(e) {
				last = e
			} else if _, err := d.ExecContext(ctx, "DELETE FROM discarded_files WHERE name=$1", name); err != nil {
				last = err
			}
		}
	}
	if e := rows.Err(); e != nil {
		return e
	}
	return last
}

// Claim one source each minute. A crash or uncertain response leaves a retry lease.
// No provider request ever runs on the feed request path.
func recheck(ctx context.Context) error {
	var url string
	d := db.From(ctx)
	err := d.QueryRowContext(ctx, `WITH candidate AS (
 SELECT coalesce(canonical,url) k,url FROM sources s
 WHERE checked_at<now()-interval '1 day' AND coalesce(retry_at,now())<=now()
 AND EXISTS(SELECT FROM posts WHERE source_url=s.url AND NOT removed)
 ORDER BY priority DESC,checked_at LIMIT 1 FOR UPDATE SKIP LOCKED),
 claim AS (UPDATE sources s SET retry_at=now()+CASE failures WHEN 0 THEN interval '1 hour' WHEN 1 THEN interval '4 hours' ELSE interval '1 day' END, failures=least(failures+1,3),priority=false FROM candidate WHERE coalesce(s.canonical,s.url)=k RETURNING s.url)
 SELECT url FROM candidate`).Scan(&url)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	if providerName(url) != "" {
		_, _ = inspect(ctx, url, "check")
	}
	return nil
}
