import { useEvents } from '../hooks/useEvents';
import EventCard from '../components/EventCard';

function EventsPage() {
  const { data: events, isLoading, error } = useEvents();

  if (isLoading) return <div className="loading">Loading events...</div>;
  if (error) return <div className="error">Error loading events</div>;

  return (
    <div className="events-page">
      <h1>Upcoming Events</h1>
      <div className="events-grid">
        {events?.map((event) => (
          <EventCard key={event.id} event={event} />
        ))}
      </div>
    </div>
  );
}

export default EventsPage;
