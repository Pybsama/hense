import { useEffect, useState } from 'react';
import { suggested } from './Providers';
import { Icon } from './Icon';

export const modelLimit = 3;
const normalize = (value: string) => value.toLowerCase().replace(/[^a-z0-9]+/g, '');
export function ModelTags({
    url,
    tags,
    choose,
}: {
    url: string;
    tags: string[];
    choose: (selected: string[]) => void;
}) {
    const [models, setModels] = useState<string[]>([]);
    const [error, failed] = useState(false);
    const [more, expand] = useState(false);
    const [query, search] = useState('');
    function load() {
        failed(false);
        import('../../reader/models.json').then((data) => setModels(data.default)).catch(() => failed(true));
    }
    useEffect(load, []);
    const selected = new Set(tags);
    const recommended = suggested(models, url);
    const terms = query.trim().toLowerCase().split(/\s+/).map(normalize);
    const results = more
        ? [...new Set([...recommended, ...models])].filter(
              (m) => !selected.has(m) && terms.every((term) => normalize(m).includes(term)),
          )
        : [];
    function chip(m: string) {
        const on = selected.has(m);
        return (
            <button
                type="button"
                className="chip"
                key={m}
                aria-pressed={on}
                disabled={!on && tags.length >= modelLimit}
                onClick={() => choose(on ? tags.filter((t) => t !== m) : [...tags, m])}
            >
                {on && <Icon name="check" />}
                {m}
            </button>
        );
    }
    return (
        <div>
            <div className="between">
                <div className="row">
                    <b>Model tags</b>
                    <small role="status">
                        {tags.length ? tags.length + ' of ' + modelLimit : 'Up to ' + modelLimit}
                    </small>
                </div>
                {error ? (
                    <button type="button" className="accent mini" onClick={load}>
                        Retry loading models
                    </button>
                ) : (
                    <button
                        type="button"
                        aria-expanded={more}
                        className="accent mini"
                        onClick={() => {
                            expand(!more);
                            search('');
                        }}
                    >
                        {more ? 'Done' : 'More models'}
                    </button>
                )}
            </div>
            <div className="row wrap modelList">
                {[...new Set([...tags, ...(more ? [] : recommended.slice(0, 4))])].map(chip)}
            </div>
            {more && (
                <>
                    <input
                        autoFocus
                        type="search"
                        aria-label="Search models"
                        placeholder="Search models"
                        value={query}
                        onChange={(e) => {
                            search(e.target.value);
                            e.target.nextElementSibling?.scrollTo(0, 0);
                        }}
                    />
                    <div className="row wrap modelList modelResults" aria-label="Available models" role="group">
                        {results.map(chip)}
                        {!results.length && !!models.length && <small role="status">No other models match.</small>}
                    </div>
                </>
            )}
        </div>
    );
}
