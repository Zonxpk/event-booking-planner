import axios from 'axios';
import type { Event, Booking, CreateEventRequest, CreateBookingRequest } from '../../types';

const api = axios.create({
  baseURL: '/api',
  headers: {
    'Content-Type': 'application/json',
  },
});

// Events API
export const eventsApi = {
  getAll: async (): Promise<Event[]> => {
    const { data } = await api.get('/events');
    return data;
  },

  getById: async (id: string): Promise<Event> => {
    const { data } = await api.get(`/events/${id}`);
    return data;
  },

  create: async (eventData: CreateEventRequest): Promise<Event> => {
    const { data } = await api.post('/events', eventData);
    return data;
  },

  update: async (id: string, eventData: Partial<CreateEventRequest>): Promise<Event> => {
    const { data } = await api.put(`/events/${id}`, eventData);
    return data;
  },

  delete: async (id: string): Promise<void> => {
    await api.delete(`/events/${id}`);
  },
};

// Bookings API
export const bookingsApi = {
  getAll: async (): Promise<Booking[]> => {
    const { data } = await api.get('/bookings');
    return data;
  },

  getById: async (id: string): Promise<Booking> => {
    const { data } = await api.get(`/bookings/${id}`);
    return data;
  },

  create: async (bookingData: CreateBookingRequest): Promise<Booking> => {
    const { data } = await api.post('/bookings', bookingData);
    return data;
  },

  cancel: async (id: string): Promise<Booking> => {
    const { data } = await api.patch(`/bookings/${id}/cancel`);
    return data;
  },
};

export default api;
