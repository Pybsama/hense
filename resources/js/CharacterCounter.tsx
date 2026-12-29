export const postLimit = 2000;
export const replyLimit = 1600;

export function CharacterCounter({ value, limit }: { value: string; limit: number }) {
    // Match the browser's maxLength, including its handling of emoji.
    const left = Math.max(0, limit - value.length);
    if (left > limit / 10) return null;
    const label = left === 0 ? 'Character limit reached' : `${left} character${left === 1 ? '' : 's'} remaining`;
    return (
        <span className="characterCounter" data-full={left === 0} title={label}>
            <span aria-hidden="true">{left} left</span>
            <span className="counterLabel" role="status">
                {label}
            </span>
        </span>
    );
}
