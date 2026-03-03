import { useState, useEffect } from 'react';

export interface Alert {
    id: string;
    org_id: string;
    member_id: string;
    app_domain: string;
    detection_types: string[];
    confidence_scores: Record<string, number>;
    action_taken: string;
    severity: 'critical' | 'high' | 'medium' | 'low';
    status: 'open' | 'reviewed' | 'dismissed';
    feedback?: { verdict: string };
    justification_text?: string;
    created_at: string;
}

export interface PaginationResponse {
    data: Alert[];
    next_cursor?: string;
}

const MOCK_ALERTS: Alert[] = [
    {
        id: '1',
        org_id: 'org-1',
        member_id: 'mem-1',
        app_domain: 'chatgpt.com',
        detection_types: ['pii', 'credentials'],
        confidence_scores: { pii: 0.95, credentials: 0.8 },
        action_taken: 'blocked',
        severity: 'critical',
        status: 'open',
        created_at: new Date(Date.now() - 1000 * 60 * 5).toISOString(),
    },
    {
        id: '2',
        org_id: 'org-1',
        member_id: 'mem-2',
        app_domain: 'github.com/copilot',
        detection_types: ['source_code'],
        confidence_scores: { source_code: 0.75 },
        action_taken: 'warned',
        severity: 'high',
        status: 'open',
        created_at: new Date(Date.now() - 1000 * 60 * 60).toISOString(),
    },
    {
        id: '3',
        org_id: 'org-1',
        member_id: 'mem-3',
        app_domain: 'claude.ai',
        detection_types: ['financial'],
        confidence_scores: { financial: 0.5 },
        action_taken: 'monitored',
        severity: 'medium',
        status: 'reviewed',
        created_at: new Date(Date.now() - 1000 * 60 * 60 * 24).toISOString(),
    }
];

export function useAlerts(severityFilter: string) {
    const [alerts, setAlerts] = useState<Alert[]>([]);
    const [loading, setLoading] = useState(true);
    const [nextCursor, setNextCursor] = useState<string | undefined>();
    const [usingMocks, setUsingMocks] = useState(false);

    const fetchAlerts = async (cursor?: string, append = false) => {
        try {
            setLoading(true);
            let url = 'http://localhost:8080/api/v1/alerts';
            const params = new URLSearchParams();
            if (severityFilter && severityFilter !== 'all') params.append('severity', severityFilter);
            if (cursor) params.append('page_token', cursor);

            const queryString = params.toString();
            if (queryString) url += `?${queryString}`;

            const res = await fetch(url, {
                headers: { 'X-Org-ID': '00000000-0000-0000-0000-000000000000' }
            });

            if (!res.ok) throw new Error('API Failed');

            const data: PaginationResponse = await res.json();
            const fetchedAlerts = data.data || [];
            setAlerts(prev => append ? [...prev, ...fetchedAlerts] : fetchedAlerts);
            setNextCursor(data.next_cursor);
            setUsingMocks(false);
        } catch (e) {
            console.warn('Backend unavailable, falling back to mock data', e);
            setUsingMocks(true);

            // Mock Filtering
            let filtered = [...MOCK_ALERTS];
            if (severityFilter && severityFilter !== 'all') {
                filtered = filtered.filter(a => a.severity === severityFilter);
            }
            setAlerts(filtered);
            setNextCursor(undefined);
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        fetchAlerts();
    }, [severityFilter]);

    const loadMore = () => {
        if (nextCursor && !usingMocks) {
            fetchAlerts(nextCursor, true);
        }
    };

    const submitFeedback = async (id: string, verdict: string, comment: string) => {
        if (usingMocks) {
            setAlerts(prev => prev.map(a =>
                a.id === id ? { ...a, status: 'reviewed', feedback: { verdict }, justification_text: comment } : a
            ));
            return;
        }

        try {
            await fetch(`http://localhost:8080/api/v1/alerts/${id}/feedback`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', 'X-Org-ID': '00000000-0000-0000-0000-000000000000' },
                body: JSON.stringify({ verdict, comment })
            });
            // Refresh list to show updated status
            fetchAlerts();
        } catch (e) {
            console.error('Failed to submit feedback', e);
        }
    };

    return { alerts, loading, loadMore, hasMore: !!nextCursor, submitFeedback, usingMocks };
}
