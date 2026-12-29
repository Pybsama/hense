import { SignInToRead } from './Social';
import { Tool, identify } from './Providers';
import { useRemember, usePage } from '@inertiajs/react';
import { Fragment, useRef } from 'react';
import type { Post } from './pages/Feed';
import { Icon } from './Icon';

// Render the same stored text in both views. Never insert provider HTML.
function clean(m: Post['messages'][number]) {
    return m.text;
}
// Claude's public snapshots contain inline Markdown. Keep code and user prompts literal.
function emphasis(text: string, enabled: boolean) {
    if (!enabled) return text;
    return text
        .split(/(\*\*[^*\n]+\*\*)/g)
        .map((part, i) => (i % 2 ? <strong key={i}>{part.slice(2, -2)}</strong> : part));
}
function Transcript({ text, bold }: { text: string; bold: boolean }) {
    const lines = text.split('\n');
    const parts = [];
    for (let i = 0; i < lines.length;) {
        const line = lines[i++];
        if (!line.trim()) continue;
        if (line.startsWith('```')) {
            const code = [];
            while (i < lines.length && !lines[i].startsWith('```')) code.push(lines[i++]);
            i++;
            parts.push(
                <pre key={i}>
                    <code>{code.join('\n')}</code>
                </pre>,
            );
        } else if (line.includes('\t') && lines[i]?.includes('\t')) {
            const rows = [];
            while (i < lines.length && lines[i].includes('\t')) rows.push(lines[i++].split('\t'));
            parts.push(
                <div className="tableWrap" key={i}>
                    <table>
                        <thead>
                            <tr>
                                {line.split('\t').map((cell, j) => (
                                    <th key={j} scope="col">
                                        {cell}
                                    </th>
                                ))}
                            </tr>
                        </thead>
                        <tbody>
                            {rows.map((row, j) => (
                                <tr key={j}>
                                    {row.map((cell, k) => (
                                        <td key={k}>{cell}</td>
                                    ))}
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>,
            );
        } else if (/^#{1,6} /.test(line) || (lines[i]?.includes('\t') && line.length < 80)) {
            parts.push(<h3 key={i}>{line.replace(/^#{1,6} /, '')}</h3>);
        } else parts.push(<p key={i}>{emphasis(line, bold)}</p>);
    }
    return <div className="thread">{parts}</div>;
}
const fullChatLabel = 'View full chat';

export function Conversation({
    post,
    card,
}: {
    card?: boolean;
    post: Pick<Post, 'source' | 'messages' | 'models'> & {
        demo?: boolean;
        available?: boolean;
        provider?: string;
        id?: string;
    };
}) {
    const [open, setOpen] = useRemember(false, 'preview.' + (post.id || 'composer'));
    const { csrf } = usePage().props;
    function track() {
        if (post.id)
            void fetch('/write/read', {
                method: 'POST',
                keepalive: true,
                headers: { 'X-CSRF-TOKEN': String(csrf), 'Content-Type': 'application/json' },
                body: JSON.stringify({ id: post.id }),
            }).catch(() => {});
    }
    const box = useRef<HTMLDivElement>(null);
    const toggle = () => {
        const el = box.current;
        if (open && el && el.getBoundingClientRect().top < (el.closest('dialog')?.getBoundingClientRect().top ?? 72))
            el.scrollIntoView({ block: 'start' });
        if (!open) track();
        setOpen(!open);
        requestAnimationFrame(() =>
            box.current?.querySelector<HTMLButtonElement>(open ? '.read' : '.fold')?.focus({ preventScroll: true }),
        );
    };
    const provider = post.provider || identify(post.source)?.name || 'Conversation';
    const name = (m: Post['messages'][number], i: number) =>
        m.role === 'user' ? (i ? 'Follow-up' : 'Original prompt') : provider;
    const has = post.messages.length > 0;
    const linkOnly = !has && post.available !== false;
    const Summary = card ? 'div' : 'button';
    return (
        <div ref={box} className={'chat' + (linkOnly ? ' linkOnly' : open ? ' reading' : '')}>
            <div className="chathead row">
                <b className="row">
                    <Tool name={provider} />
                </b>
                {has && open ? (
                    <button className="fold" aria-expanded="true" onClick={toggle}>
                        Collapse
                        <Icon name="chevron-down" />
                    </button>
                ) : (
                    post.models.length > 0 && (
                        <div className="chatModels">
                            {post.models.map((m) => (
                                <span className="tag" key={m}>
                                    {m}
                                </span>
                            ))}
                        </div>
                    )
                )}
            </div>
            {post.available === false ? (
                <div className="section muted">Original conversation unavailable. This post is still here.</div>
            ) : (
                <>
                    {!has ? null : open ? (
                        post.messages.map((m, i) => (
                            <div className="turn" key={i}>
                                <b className={m.role === 'user' ? 'accent' : ''}>{name(m, i)}</b>
                                {m.attachment && <p className="muted">Attachment available in the original chat</p>}
                                <Transcript text={clean(m)} bold={provider === 'Claude' && m.role === 'assistant'} />
                            </div>
                        ))
                    ) : (
                        <Summary className="overview flat" onClick={card ? undefined : toggle}>
                            <div className="summary">
                                {post.messages.slice(0, 2).map((m, i) => (
                                    <Fragment key={i}>
                                        <b>{name(m, i)}</b>
                                        {m.attachment && <small>Attachment in original chat</small>}
                                        {m.text && (
                                            <span>
                                                {emphasis(
                                                    clean(m).split('\n\n').slice(0, 2).join(' ').replace(/\s+/g, ' '),
                                                    provider === 'Claude' && m.role === 'assistant',
                                                )}
                                            </span>
                                        )}
                                    </Fragment>
                                ))}
                            </div>
                        </Summary>
                    )}
                    <div className="chatactions">
                        {has && !open && (
                            <button className="read" aria-expanded="false" onClick={toggle}>
                                Read preview
                                <Icon name="chevron-down" />
                            </button>
                        )}
                        {post.demo ? (
                            <small className="muted">Demo conversation</small>
                        ) : post.source ? (
                            <a
                                onClick={track}
                                className="outside"
                                target="_blank"
                                rel="noopener noreferrer"
                                href={post.source}
                            >
                                {fullChatLabel}
                            </a>
                        ) : (
                            <SignInToRead>{fullChatLabel}</SignInToRead>
                        )}
                    </div>
                </>
            )}
        </div>
    );
}
