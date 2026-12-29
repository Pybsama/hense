-- Fixed IDs make a second run safe. A conflicting handle or email rolls back the transaction.
INSERT INTO users(identity,email,handle,name,bio) VALUES
('d0000000-0000-4000-8000-000000000001','maya@example.test','demo_maya','Maya Chen','Making small tools for everyday problems.'),
('d0000000-0000-4000-8000-000000000002','eli@example.test','demo_eli','Eli Park','Designer, map collector and weekend cyclist.'),
('d0000000-0000-4000-8000-000000000003','ada@example.test','demo_ada','Ada Okafor','I teach music and build things for my students.')
ON CONFLICT (identity) DO NOTHING;

-- These are fictional transcripts. Never send them to a provider for rechecking.
INSERT INTO sources(url,checked_at) VALUES
('demo:Codex','infinity'),('demo:ChatGPT','infinity'),('demo:Claude','infinity')
ON CONFLICT DO NOTHING;

INSERT INTO posts(id,owner,source_url,description,preview,published_at) VALUES
('d1000000-0000-4000-8000-000000000001','d0000000-0000-4000-8000-000000000001','demo:Codex',
'I got tired of loading subtitles after every episode. So I built a Chrome extension that switches tracks when the next episode starts.',
'[{"role":"user","text":"Can you match subtitle files to episodes automatically?"},{"role":"assistant","text":"Let the viewer choose a folder once. Index each file by season and episode, then switch tracks when the video changes."},{"role":"user","text":"What if an episode is missing?"},{"role":"assistant","text":"Clear the previous track and show a small notice so the subtitles never fall behind."}]',now()-interval '10 minutes'),
('d1000000-0000-4000-8000-000000000002','d0000000-0000-4000-8000-000000000002','demo:ChatGPT',
'I asked ChatGPT to plan a bike ride using only the streets I usually skip. Found a bakery two blocks from home.',
'[{"role":"user","text":"How can I explore my neighbourhood in half an hour without following my usual route?"},{"role":"assistant","text":"Mark your usual streets on a map. Pick three unfamiliar side streets and connect them into a short loop on quiet roads."}]',now()-interval '2 hours'),
('d1000000-0000-4000-8000-000000000003','d0000000-0000-4000-8000-000000000003','demo:Claude',
'My students kept rushing through the rests. We turned the silence into a game.',
'[{"role":"user","text":"Give me a five-minute rhythm exercise for a class of eight."},{"role":"assistant","text":"Have half the class clap a steady beat. The others silently count four beats before joining in. Swap groups each round."}]',now()-interval '1 day')
ON CONFLICT (id) DO NOTHING;

INSERT INTO likes(member,post) VALUES
('d0000000-0000-4000-8000-000000000002','d1000000-0000-4000-8000-000000000001'),
('d0000000-0000-4000-8000-000000000003','d1000000-0000-4000-8000-000000000001'),
('d0000000-0000-4000-8000-000000000001','d1000000-0000-4000-8000-000000000002')
ON CONFLICT DO NOTHING;
INSERT INTO follows(member,target) VALUES
('d0000000-0000-4000-8000-000000000001','d0000000-0000-4000-8000-000000000002')
ON CONFLICT DO NOTHING;
INSERT INTO replies(id,author,post,parent,body) VALUES
('d2000000-0000-4000-8000-000000000001','d0000000-0000-4000-8000-000000000002','d1000000-0000-4000-8000-000000000001',NULL,'Does it work if I skip an episode?'),
('d2000000-0000-4000-8000-000000000002','d0000000-0000-4000-8000-000000000001','d1000000-0000-4000-8000-000000000001','d2000000-0000-4000-8000-000000000001','Yes! It matches the episode number each time.')
ON CONFLICT (id) DO NOTHING;
