import { Alert } from '../hooks/useAlerts';
import { format } from 'date-fns';

interface Props {
    alerts: Alert[];
    onRowClick: (alert: Alert) => void;
    onLoadMore: () => void;
    hasMore: boolean;
}

export function AlertTable({ alerts, onRowClick, onLoadMore, hasMore }: Props) {
    return (
        <div className="table-container">
            <table>
                <thead>
                    <tr>
                        <th>ID</th>
                        <th>Severity</th>
                        <th>Detections</th>
                        <th>App Domain</th>
                        <th>Action Taken</th>
                        <th>Status</th>
                        <th>Timestamp</th>
                    </tr>
                </thead>
                <tbody>
                    {alerts.map(alert => (
                        <tr key={alert.id} onClick={() => onRowClick(alert)}>
                            <td>
                                <span style={{ fontFamily: 'monospace', fontSize: '0.875rem' }}>
                                    {alert.id.slice(0, 8)}
                                </span>
                            </td>
                            <td>
                                <span className={`badge badge-${alert.severity}`}>
                                    {alert.severity}
                                </span>
                            </td>
                            <td>
                                <div style={{ display: 'flex', flexWrap: 'wrap', gap: '0.25rem' }}>
                                    {alert.detection_types.map(t => (
                                        <span key={t} className="tag">{t.replace('_', ' ')}</span>
                                    ))}
                                </div>
                            </td>
                            <td>{alert.app_domain}</td>
                            <td><span style={{ textTransform: 'capitalize' }}>{alert.action_taken}</span></td>
                            <td>
                                <span style={{ color: alert.status === 'open' ? 'var(--accent-warning)' : 'var(--text-secondary)' }}>
                                    {alert.status}
                                </span>
                            </td>
                            <td>{format(new Date(alert.created_at), 'MMM dd HH:mm')}</td>
                        </tr>
                    ))}
                    {alerts.length === 0 && (
                        <tr>
                            <td colSpan={7} style={{ textAlign: 'center', padding: '3rem', color: 'var(--text-secondary)' }}>
                                No alerts match the current filters.
                            </td>
                        </tr>
                    )}
                </tbody>
            </table>

            {hasMore && (
                <div style={{ padding: '1rem', display: 'flex', justifyContent: 'center', borderTop: '1px solid var(--border-color)' }}>
                    <button
                        onClick={onLoadMore}
                        style={{
                            background: 'var(--bg-panel)',
                            border: '1px solid var(--border-color)',
                            color: 'var(--text-primary)',
                            padding: '0.5rem 1rem',
                            borderRadius: 'var(--radius)',
                            cursor: 'pointer',
                            fontSize: '0.875rem'
                        }}
                    >
                        Load More
                    </button>
                </div>
            )}
        </div>
    );
}
