import { useParams } from 'react-router-dom';
import { useEvent } from '../hooks/useEvents';
import { useCreateBooking } from '../hooks/useBookings';

function EventDetailPage() {
  const { id } = useParams<{ id: string }>();
  const { data: event, isLoading, error } = useEvent(id!);
  const createBooking = useCreateBooking();

  const handleBooking = () => {
    if (event) {
      createBooking.mutate({ eventId: event.id, tickets: 1 });
    }
  };

  if (isLoading) return <div className="loading">Loading event...</div>;
  if (error || !event) return <div className="error">Event not found</div>;

  return (
    <div className="event-detail-page">
      <div className="event-header">
        <h1>{event.title}</h1>
        <span className="event-date">{new Date(event.date).toLocaleDateString()}</span>
      </div>
      <div className="event-content">
        <div className="event-info">
          <p className="description">{event.description}</p>
          <p className="location">📍 {event.location}</p>
          <p className="price">💰 ${event.price}</p>
          <p className="capacity">👥 {event.availableSeats} seats available</p>
        </div>
        <div className="event-actions">
          <button 
            onClick={handleBooking} 
            disabled={createBooking.isPending || event.availableSeats === 0}
            className="book-button"
          >
            {createBooking.isPending ? 'Booking...' : 'Book Now'}
          </button>
        </div>
      </div>
    </div>
  );
}

export default EventDetailPage;
