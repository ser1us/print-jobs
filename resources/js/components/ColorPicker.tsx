import { useT } from '../lang';
import type { ColorOption, EarlierColor } from '../colors';

interface Props {
    options: ColorOption[];
    earlier: EarlierColor[];
    /** A colour like #1e90ff, or an empty string. */
    value: string;
    onChange: (color: string) => void;
}

export function ColorPicker({ options, earlier, value, onChange }: Props) {
    const t = useT();
    const chosen = [...options, ...earlier].find(({ color }) => color === value);
    const own = value !== '' && !chosen;

    return (
        <div className="flex flex-col gap-3 rounded-md border border-stone-300 bg-white p-3">
            {earlier.length > 0 && <p className="text-stone-600">{t('In stock')}</p>}
            <Swatches group="color" options={options} value={value} onChange={onChange} />
            {earlier.length > 0 && (
                <>
                    <p className="text-stone-600">{t('From your earlier prints')}</p>
                    <Swatches
                        group="earlier-color"
                        options={earlier.map(({ color, name, print }) => ({ color, name: `${name} (${print})` }))}
                        value={value}
                        onChange={onChange}
                    />
                </>
            )}
            <label className="flex cursor-pointer items-center gap-3">
                <input
                    type="color"
                    value={value || '#ffffff'}
                    onChange={(event) => onChange(event.target.value)}
                    className={`h-10 w-14 cursor-pointer rounded-md border bg-white p-1 ${own ? 'border-teal-700 outline-2 outline-teal-700' : 'border-stone-300'}`}
                />
                {t('Another colour')}
            </label>
            {value !== '' && <p>{t('Your colour: :name', { name: chosen?.name ?? value })}</p>}
        </div>
    );
}

function Swatches({
    group,
    options,
    value,
    onChange,
}: {
    group: string;
    options: ColorOption[];
    value: string;
    onChange: (color: string) => void;
}) {
    return (
        <div className="flex flex-wrap gap-2">
            {options.map(({ color, name }) => (
                <label
                    key={color}
                    title={name}
                    className="size-10 cursor-pointer rounded-full border border-stone-300 outline-offset-2 outline-teal-700 has-checked:outline-3 has-focus-visible:outline-3"
                    style={{ background: color }}
                >
                    <input
                        type="radio"
                        name={group}
                        aria-label={name}
                        checked={color === value}
                        onChange={() => onChange(color)}
                        className="sr-only"
                    />
                </label>
            ))}
        </div>
    );
}
