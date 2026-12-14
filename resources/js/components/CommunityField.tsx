type Props = {
    label: string;
    value: string;
    onChange: (value: string) => void;
    type?: string;
    autoComplete?: string;
    hint?: string;
    arabic?: boolean;
    required?: boolean;
};

/** One labelled input of a community form. */
export default function CommunityField({ label, value, onChange, hint, arabic, type = 'text', ...rest }: Props) {
    return (
        <label>
            <span>{label}</span>
            <input
                {...rest}
                type={type}
                value={value}
                dir={arabic ? 'rtl' : undefined}
                lang={arabic ? 'ar' : undefined}
                onChange={(event) => onChange(event.target.value)}
            />
            {hint && <small>{hint}</small>}
        </label>
    );
}
