import { useState } from 'react';
import { Activity, AlertTriangle } from 'lucide-react';
import { useAlerts, Alert } from '../hooks/useAlerts';
import { AlertTable } from './AlertTable';
import { AlertDetailPanel } from './AlertDetailPanel';

export function Dashboard() {
    const [severityFilter, setSeverityFilter] = useState('all');
    const { alerts, loading, hasMore, loadMore, submitFeedback, usingMocks } = useAlerts(severityFilter);
    const [selectedAlert, setSelectedAlert] = useState<Alert | null>(null);

    const totalAlerts = alerts.length;
    const criticalAlerts = alerts.filter(a => a.severity === 'critical').length;
    const reviewedAlerts = alerts.filter(a => a.status === 'reviewed').length;

    return (
        <div className="dashboard-container">
            <header className="header">
                <h1>Operation Sentinel</h1>
                {usingMocks && (
                    <div className="badge badge-medium" style={{ opacity: 0.8 }}>
                        <AlertTriangle size={14} style={{ marginRight: '4px' }} />
                        Using Mock Data Engine
                    </div>
                )}
            </header>

            <div className="stats-bar">
                <div className="stat-card">
                    <div className="stat-label">Total Alerts</div>
                    <div className="stat-value">{totalAlerts}</div>
                </div>
                <div className="stat-card" style={{ borderLeft: '4px solid var(--accent-critical)' }}>
                    <div className="stat-label" style={{ color: 'var(--accent-critical)' }}>Critical Threats</div>
                    <div className="stat-value" style={{ color: 'var(--accent-critical)' }}>{criticalAlerts}</div>
                </div>
                <div className="stat-card">
                    <div className="stat-label">Reviewed</div>
                    <div className="stat-value">{reviewedAlerts}</div>
                </div>
            </div>

            <div className="filters-bar">
                <label htmlFor="severity" style={{ fontSize: '0.875rem', color: 'var(--text-secondary)' }}>
                    Filter by Severity:
                </label>
                <select
                    id="severity"
                    value={severityFilter}
                    onChange={(e) => setSeverityFilter(e.target.value)}
                    className="filter-select"
                >
                    <option value="all">All Severities</option>
                    <option value="critical">Critical</option>
                    <option value="high">High</option>
                    <option value="medium">Medium</option>
                    <option value="low">Low</option>
                </select>
                <div style={{ marginLeft: 'auto', fontSize: '0.875rem', color: 'var(--text-secondary)' }}>
                    Showing {alerts.length} alerts
                </div>
            </div>

            {loading && alerts.length === 0 ? (
                <div className="loader">
                    <Activity size={32} />
                </div>
            ) : (
                <AlertTable
                    alerts={alerts}
                    onRowClick={setSelectedAlert}
                    onLoadMore={loadMore}
                    hasMore={hasMore}
                />
            )}

            <AlertDetailPanel
                alert={selectedAlert}
                onClose={() => setSelectedAlert(null)}
                onSubmitFeedback={submitFeedback}
            />
        </div>
    );
}
