package reader

import (
	"context"
	"fmt"
	"go.laravel.com/db"
)

// LocalShare supports the development seed command. It never replaces a published excerpt.
func LocalShare(ctx context.Context, mode, url, caption string) error {
	source := publicSource(url)
	if source == "" || mode != "import" && mode != "check" {
		return fmt.Errorf("unsupported share")
	}
	if mode == "check" {
		_, err := inspect(ctx, source, "check")
		if err == nil {
			fmt.Println("Public share confirmed")
		}
		return err
	}
	messages, e := inspect(ctx, source, "preview")
	if e != nil {
		return e
	}
	result, e := db.From(ctx).ExecContext(ctx, `INSERT INTO posts(handle,source_url,description,preview,original_url)
 SELECT 'local',s.url,$2,$3,NULLIF($4,$1) FROM sources s WHERE s.url=$1 AND s.available AND NOT EXISTS (
 SELECT FROM posts p JOIN sources other ON other.url=p.source_url WHERE p.handle='local' AND coalesce(s.canonical,s.url)=coalesce(other.canonical,other.url))
 ON CONFLICT DO NOTHING`, source, caption, string(messages), url)
	if e != nil {
		return e
	}
	if n, _ := result.RowsAffected(); n == 0 {
		fmt.Println("No post added. Existing snapshots preserved.")
	} else {
		fmt.Println("Added local post")
	}
	return nil
}
