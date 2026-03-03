import { describe, it, expect, vi } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';
import { AlertTable } from '../components/AlertTable';
import { Alert } from '../hooks/useAlerts';

const mockAlerts: Alert[] = [
    {
        id: 'test-1',
        org_id: 'org-1',
        member_id: 'mem-1',
        app_domain: 'test.com',
        detection_types: ['pii'],
        confidence_scores: { pii: 0.9 },
        action_taken: 'blocked',
        severity: 'critical',
        status: 'open',
        created_at: new Date().toISOString()
    }
];

describe('AlertTable', () => {
    it('renders alerts correctly', () => {
        const onRowClick = vi.fn();
        const onLoadMore = vi.fn();

        render(
            <AlertTable
                alerts={mockAlerts}
                onRowClick={onRowClick}
                onLoadMore={onLoadMore}
                hasMore={false}
            />
        );

        expect(screen.getByText('test-1')).toBeDefined();
        expect(screen.getByText('test.com')).toBeDefined();
        expect(screen.getByText('blocked')).toBeDefined();
        expect(screen.getByText('critical')).toBeDefined();
    });

    it('calls onRowClick when a row is clicked', () => {
        const onRowClick = vi.fn();

        render(
            <AlertTable
                alerts={mockAlerts}
                onRowClick={onRowClick}
                onLoadMore={vi.fn()}
                hasMore={false}
            />
        );

        // Clicking the row (we click the text cell)
        fireEvent.click(screen.getByText('test.com'));
        expect(onRowClick).toHaveBeenCalledWith(mockAlerts[0]);
    });
});
