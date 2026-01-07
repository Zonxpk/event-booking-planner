import { useBookings, useCancelBooking } from '../hooks/useBookings';

function BookingsPage() {
  const { data: bookings, isLoading, error } = useBookings();
  const cancelBooking = useCancelBooking();

  if (isLoading) return <div className="loading">Loading bookings...</div>;
  if (error) return <div className="error">Error loading bookings</div>;

  return (
    <div className="bookings-page">
      <h1>My Bookings</h1>
      {bookings?.length === 0 ? (
        <p className="no-bookings">You don't have any bookings yet.</p>
      ) : (
        <div className="bookings-list">
          {bookings?.map((booking) => (
            <div key={booking.id} className="booking-card">
              <div className="booking-info">
                <h3>{booking.eventTitle}</h3>
                <p>📅 {new Date(booking.eventDate).toLocaleDateString()}</p>
                <p>🎫 {booking.tickets} ticket(s)</p>
                <p>💰 Total: ${booking.totalPrice}</p>
                <span className={`status status-${booking.status}`}>
                  {booking.status}
                </span>
              </div>
              <div className="booking-actions">
                {booking.status === 'confirmed' && (
                  <button
                    onClick={() => cancelBooking.mutate(booking.id)}
                    disabled={cancelBooking.isPending}
                    className="cancel-button"
                  >
                    Cancel Booking
                  </button>
                )}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

export default BookingsPage;
