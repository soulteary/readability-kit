use dom_query::Document;

#[allow(clippy::wildcard_imports)]
use crate::glob::*;
use crate::helpers::{get_node_matching_string, is_probably_visible};

/// Estimates whether the document is readable in a *quick-and-dirty* way.
///
///
/// # Arguments
///
/// * `doc` - The reference to the [`dom_query::Document`] to check.
/// * `min_score` - The minimum score required for the document to be considered readable. Defaults to 20.0.
/// * `min_content_length` - The minimum content length required for the document to be considered readable. Defaults to 140.
///
/// # Returns
///
/// True if the document is readable, false otherwise.
pub fn is_probably_readable(
    doc: &Document,
    min_score: Option<f32>,
    min_content_length: Option<usize>,
) -> bool {
    is_probably_readable_mode(doc, min_score, min_content_length, false)
}

pub(crate) fn is_probably_readable_mode(
    doc: &Document,
    min_score: Option<f32>,
    min_content_length: Option<usize>,
    chromium_mode: bool,
) -> bool {
    let min_score = min_score.unwrap_or(MIN_SCORE);
    let min_content_length = min_content_length.unwrap_or(MIN_CONTENT_LENGTH);

    let mut nodes = doc.select("p,pre,article").nodes().to_vec();

    let br_parent_sel = doc.select("div > br").parent();
    let br_parent_nodes = br_parent_sel.nodes();
    nodes.extend_from_slice(br_parent_nodes);

    let mut score: f32 = 0.0;

    nodes.iter().any(|node| {
        if !is_probably_visible(node) {
            return false;
        }
        let match_string = get_node_matching_string(node);

        if !match_string.is_empty()
            && if chromium_mode {
                crate::chromium::match_unlikely(&match_string)
            } else {
                UNLIKELY_CANDIDATES.iter().any(|p| match_string.contains(p))
                    && !MAYBE_CANDIDATES.iter().any(|p| match_string.contains(p))
            }
        {
            return false;
        }

        if MATCHER_LI_P.match_element(node) {
            return false;
        }

        let text_content_length = node.text().trim().encode_utf16().count();
        if text_content_length < min_content_length {
            return false;
        }

        score += ((text_content_length - min_content_length) as f32).sqrt();
        score > min_score
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn readerability_requires_a_score_above_the_threshold() {
        let single = Document::from("<p>abcde</p>");
        let pair = Document::from("<p>abcde</p><p>abcde</p>");

        for chromium_mode in [false, true] {
            assert!(!is_probably_readable_mode(
                &single,
                Some(2.0),
                Some(1),
                chromium_mode
            ));
            assert!(is_probably_readable_mode(
                &pair,
                Some(2.0),
                Some(1),
                chromium_mode
            ));
        }
    }

    #[test]
    fn readerability_counts_utf16_units_for_astral_characters() {
        let doc = Document::from(format!("<p>{}</p>", "😀".repeat(141)).as_str());
        for chromium_mode in [false, true] {
            assert!(is_probably_readable_mode(
                &doc,
                Some(1.0),
                Some(140),
                chromium_mode
            ));
        }
    }
}
