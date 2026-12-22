export type BoardMenuOption = {
	value: string;
	label: string;
	children?: BoardMenuOption[];
};

export function boardMenuOptions(options: {
	owner: boolean;
	showArchived: boolean;
	subcardsCollapsed: boolean;
}): BoardMenuOption[] {
	const result: BoardMenuOption[] = [
		{
			value: 'board-group',
			label: 'Board',
			children: [
				{ value: 'refresh', label: 'Refresh board' },
				...(options.owner
					? [
							{ value: 'copy', label: 'Copy board' },
							{ value: 'rename', label: 'Rename board' }
						]
					: [])
			]
		},
		{
			value: 'view-group',
			label: 'View',
			children: [
				{
					value: 'toggle-archived',
					label: options.showArchived ? 'Hide archived cards' : 'Show archived cards'
				},
				{
					value: 'toggle-subcards',
					label: options.subcardsCollapsed ? 'Expand sub-cards' : 'Collapse sub-cards'
				}
			]
		}
	];
	result.push({
		value: 'data-group',
		label: 'Import / export',
		children: [
			{ value: 'export-json', label: 'Export JSON' },
			{ value: 'export-csv', label: 'Export CSV' },
			{ value: 'import-json', label: 'Import JSON' },
			{ value: 'import-csv', label: 'Import CSV' }
		]
	});
	if (options.owner) {
		result.push({
			value: 'danger-group',
			label: 'Danger zone',
			children: [{ value: 'delete', label: 'Delete board' }]
		});
	}
	return result;
}
