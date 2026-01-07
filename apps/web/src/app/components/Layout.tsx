import { Outlet, Link } from 'react-router-dom';

function Layout() {
  return (
    <div className="app-layout">
      <header className="header">
        <nav className="nav">
          <Link to="/" className="logo">
            Event Booking Planner
          </Link>
          <ul className="nav-links">
            <li>
              <Link to="/events">Events</Link>
            </li>
            <li>
              <Link to="/events/create">Create Event</Link>
            </li>
            <li>
              <Link to="/bookings">My Bookings</Link>
            </li>
          </ul>
        </nav>
      </header>
      <main className="main-content">
        <Outlet />
      </main>
      <footer className="footer">
        <p>&copy; 2026 Event Booking Planner. All rights reserved.</p>
      </footer>
    </div>
  );
}

export default Layout;
