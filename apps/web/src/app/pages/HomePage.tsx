function HomePage() {
  return (
    <div className="home-page">
      <section className="hero">
        <h1>Plan Your Perfect Event</h1>
        <p>Discover and book amazing events or create your own</p>
      </section>
      <section className="features">
        <div className="feature">
          <h3>Browse Events</h3>
          <p>Find events that match your interests</p>
        </div>
        <div className="feature">
          <h3>Easy Booking</h3>
          <p>Book tickets in just a few clicks</p>
        </div>
        <div className="feature">
          <h3>Create Events</h3>
          <p>Host your own events and manage bookings</p>
        </div>
      </section>
    </div>
  );
}

export default HomePage;
