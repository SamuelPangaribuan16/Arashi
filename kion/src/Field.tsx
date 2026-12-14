import { INPUT, LABEL } from './card';

interface FieldProps {
	label: string;
	type: string;
	value: string;
	autoComplete: string;
	onChange: (_v: string) => void;
}

/** A labelled input of the account forms. */
export default function Field(p: FieldProps) {
	return (
		<label className={LABEL}>
			{p.label}
			<input
				className={INPUT}
				type={p.type}
				value={p.value}
				autoComplete={p.autoComplete}
				onChange={(e) => p.onChange(e.target.value)}
			/>
		</label>
	);
}
