import { Link } from 'react-router-dom';
import type { Event } from '../../types';

interface EventCardProps {
  event: Event;
}

function EventCard({ event }: EventCardProps) {
  return (
    <div className="event-card">
      <div className="event-card-content">
        <h3>{event.title}</h3>
        <p className="event-date">📅 {new Date(event.date).toLocaleDateString()}</p>
        <p className="event-location">📍 {event.location}</p>
        <p className="event-price">💰 ${event.price}</p>
      </div>
      <Link to={`/events/${event.id}`} className="view-button">
        View Details
      </Link>
    </div>
  );
}

export default EventCard;
