import { useState } from 'react';
import { X, ShieldAlert, ShieldCheck } from 'lucide-react';
import { Alert } from '../hooks/useAlerts';
import { format } from 'date-fns';

interface Props {
    alert: Alert | null;
    onClose: () => void;
    onSubmitFeedback: (id: string, verdict: string, comment: string) => void;
}

export function AlertDetailPanel({ alert, onClose, onSubmitFeedback }: Props) {
    const [comment, setComment] = useState('');

    if (!alert) return null;

    const handleFeedback = (verdict: string) => {
        onSubmitFeedback(alert.id, verdict, comment);
        onClose();
    };

    return (
        <div className="panel-overlay" onClick={onClose}>
            <div className="panel" onClick={e => e.stopPropagation()}>
                <div className="panel-header">
                    <h2>Alert Detail</h2>
                    <button className="close-btn" onClick={onClose}><X size={20} /></button>
                </div>

                <div className="panel-body">
                    <div className="detail-section">
                        <span className="detail-label">Status</span>
                        <span className={`badge badge-${alert.severity}`}>{alert.status}</span>
                    </div>

                    <div className="detail-section">
                        <span className="detail-label">Time</span>
                        <div className="detail-value">{format(new Date(alert.created_at), 'MMM dd, yyyy HH:mm:ss')}</div>
                    </div>

                    <div className="detail-section">
                        <span className="detail-label">App Domain</span>
                        <div className="detail-value">{alert.app_domain}</div>
                    </div>

                    <div className="detail-section">
                        <span className="detail-label">Detection Context</span>
                        <div className="detail-value" style={{ display: 'flex', flexDirection: 'column', gap: '0.5rem' }}>
                            {Object.entries(alert.confidence_scores).map(([type, score]) => (
                                <div key={type} style={{ display: 'flex', justifyContent: 'space-between' }}>
                                    <span style={{ textTransform: 'capitalize' }}>{type.replace('_', ' ')}</span>
                                    <span>{Math.round(score * 100)}% Confidence</span>
                                </div>
                            ))}
                        </div>
                    </div>

                    <div className="detail-section" style={{ marginTop: 'auto' }}>
                        <span className="detail-label">Analyst Feedback</span>
                        <textarea
                            className="comment-input"
                            placeholder="Add justification (optional)..."
                            value={comment}
                            onChange={e => setComment(e.target.value)}
                        />
                        <div className="feedback-actions">
                            <button
                                className="btn btn-true-positive"
                                onClick={() => handleFeedback('true_positive')}
                            >
                                <ShieldAlert size={16} /> True Positive
                            </button>
                            <button
                                className="btn btn-false-positive"
                                onClick={() => handleFeedback('false_positive')}
                            >
                                <ShieldCheck size={16} /> False Positive
                            </button>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    );
}
