import jsPDF from 'jspdf'

interface TicketData {
  title: string
  date: string
  startTime: string
  endTime: string
  location: string
  attendeeName: string
  organizerName: string
  bookingCode: string
}

export function generateTicketPdf(data: TicketData) {
  const doc = new jsPDF({ orientation: 'portrait', unit: 'mm', format: [80, 160] })
  const w = 80
  const margin = 6
  const contentW = w - margin * 2
  let y = margin + 2

  // Brand header
  doc.setFillColor(79, 70, 229)
  doc.rect(0, 0, w, 14, 'F')
  doc.setTextColor(255, 255, 255)
  doc.setFontSize(10)
  doc.setFont('helvetica', 'bold')
  doc.text('WORKSHOPIN', margin, y + 2)

  doc.setFontSize(6)
  doc.setFont('helvetica', 'normal')
  doc.text('E-TICKET', w - margin, y + 2, { align: 'right' })

  y = 20

  // Title
  doc.setTextColor(17, 24, 39)
  doc.setFontSize(9)
  doc.setFont('helvetica', 'bold')
  const titleLines = doc.splitTextToSize(data.title, contentW)
  doc.text(titleLines, margin, y)
  y += titleLines.length * 4 + 3

  // Details
  doc.setFontSize(7)
  doc.setFont('helvetica', 'normal')
  doc.setTextColor(75, 85, 99)

  doc.text('Date', margin, y)
  doc.setTextColor(17, 24, 39)
  doc.text(data.date, margin, y + 3.5)
  y += 8

  doc.setTextColor(75, 85, 99)
  doc.text('Time', margin, y)
  doc.setTextColor(17, 24, 39)
  doc.text(`${data.startTime} - ${data.endTime}`, margin, y + 3.5)
  y += 8

  doc.setTextColor(75, 85, 99)
  doc.text('Location', margin, y)
  doc.setTextColor(17, 24, 39)
  const locLines = doc.splitTextToSize(data.location || 'Online', contentW)
  doc.text(locLines, margin, y + 3.5)
  y += locLines.length * 3.5 + 4

  // Dashed separator
  doc.setDrawColor(209, 213, 219)
  doc.setLineDashPattern([2, 1.5], 0)
  doc.line(margin, y, w - margin, y)
  y += 5

  // Attendee grid
  doc.setFontSize(6)
  doc.setTextColor(107, 114, 128)
  doc.text('ATTENDEE', margin, y)
  doc.text('ORGANIZER', w / 2 + 2, y)
  y += 3.5

  doc.setFontSize(7.5)
  doc.setTextColor(17, 24, 39)
  doc.setFont('helvetica', 'bold')
  doc.text(data.attendeeName, margin, y)
  doc.text(data.organizerName, w / 2 + 2, y)
  y += 7

  // Booking code
  doc.setFillColor(249, 250, 251)
  doc.roundedRect(margin, y, contentW, 14, 2, 2, 'F')

  doc.setFontSize(6)
  doc.setTextColor(107, 114, 128)
  doc.setFont('helvetica', 'normal')
  doc.text('BOOKING CODE', w / 2, y + 4.5, { align: 'center' })

  doc.setFontSize(12)
  doc.setTextColor(17, 24, 39)
  doc.setFont('helvetica', 'bold')
  doc.text(data.bookingCode, w / 2, y + 10.5, { align: 'center' })

  // Save
  doc.save(`ticket-${data.bookingCode.toLowerCase()}.pdf`)
}
